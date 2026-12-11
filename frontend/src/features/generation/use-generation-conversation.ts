import { useEffect, useRef, useState } from 'react'
import { skipToken, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { generationQueryKeys } from '@/shared/api/query-keys'
import { GenerationRequestError } from './generation-transport'
import type { Answer, GenerationSnapshot, GenerationTransport, Questionnaire } from './generation-transport'

export interface ConversationMessage {
  id: string
  role: 'assistant' | 'learner'
  text: string
}

interface AcceptedAction {
  kind: 'answers' | 'confirm'
  version: number
}

type Phase =
  | 'prompt'
  | 'analysis'
  | 'questions'
  | 'brief'
  | 'generation'
  | 'completed'
  | 'partial'
  | 'failed'
  | 'out-of-scope'
  | 'unavailable'

type Command =
  | { kind: 'start'; prompt: string; key: string }
  | {
      kind: 'answers'
      requestId: string
      roundId: string
      version: number
      answers: Answer[]
      transcript: ConversationMessage[]
    }
  | { kind: 'confirm'; requestId: string; version: number; briefSummary: string }

const readRetry = (failureCount: number, error: Error) =>
  failureCount < 1 && (!(error instanceof GenerationRequestError) || error.status >= 500)

export function useGenerationConversation(transport: GenerationTransport, pollInterval: number) {
  const client = useQueryClient()
  const [requestId, setRequestId] = useState<string | null>(null)
  const [messages, setMessages] = useState<ConversationMessage[]>([])
  const [acceptedAction, setAcceptedAction] = useState<AcceptedAction>()
  const commandController = useRef<AbortController | null>(null)
  const startKey = useRef<{ prompt: string; key: string } | null>(null)

  useEffect(() => () => commandController.current?.abort(), [])

  const status = useQuery({
    queryKey: generationQueryKeys.status(requestId),
    queryFn: requestId ? ({ signal }) => transport.status(requestId, signal) : skipToken,
    retry: readRetry,
    refetchInterval: (query) => {
      if (query.state.status === 'error') return false
      const phase = phaseFromSnapshot(query.state.data, acceptedAction)
      return phase === 'analysis' || phase === 'generation' ? pollInterval : false
    },
  })
  const phase = requestId ? phaseFromSnapshot(status.data, acceptedAction) : 'prompt'
  const result = useQuery({
    queryKey: generationQueryKeys.result(requestId),
    queryFn:
      phase === 'completed' && requestId ? ({ signal }) => transport.result(requestId, signal) : skipToken,
    retry: readRetry,
    staleTime: Infinity,
  })

  const mutation = useMutation({
    retry: false,
    async mutationFn({ command, signal }: { command: Command; signal: AbortSignal }) {
      switch (command.kind) {
        case 'start':
          return await transport.start(command.prompt, command.key, signal)
        case 'answers':
          await transport.submit(
            command.requestId,
            { roundId: command.roundId, requirementsVersion: command.version, answers: command.answers },
            signal,
          )
          return command.requestId
        case 'confirm':
          await transport.confirm(command.requestId, command.version, signal)
          return command.requestId
      }
    },
    onSuccess(id, { command, signal }) {
      if (signal.aborted) return
      if (command.kind === 'start') {
        setRequestId(id)
        setMessages([{ id: command.key, role: 'learner', text: command.prompt }])
        return
      }
      setAcceptedAction({ kind: command.kind, version: command.version })
      if (command.kind === 'answers') {
        setMessages((previous) => [...previous, ...command.transcript])
      } else {
        setMessages((previous) => [
          ...previous,
          { id: `brief-${command.version}`, role: 'assistant', text: command.briefSummary },
          {
            id: `confirm-${command.version}`,
            role: 'learner',
            text: 'Je valide le brief. Lance la génération.',
          },
        ])
      }
      void client.invalidateQueries({ queryKey: generationQueryKeys.status(id), exact: true })
    },
    onError(_error, { command, signal }) {
      if (command.kind !== 'start' && !signal.aborted) {
        // A conflict or a lost response may mean the server already advanced the session.
        return client.invalidateQueries({
          queryKey: generationQueryKeys.status(command.requestId),
          exact: true,
        })
      }
    },
    onSettled(_data, _error, { signal }) {
      if (commandController.current?.signal === signal) commandController.current = null
    },
  })

  function run(command: Command) {
    if (commandController.current) return
    const controller = new AbortController()
    commandController.current = controller
    mutation.mutate({ command, signal: controller.signal })
  }

  function start(prompt: string) {
    if (startKey.current?.prompt !== prompt) startKey.current = { prompt, key: crypto.randomUUID() }
    run({ kind: 'start', prompt, key: startKey.current.key })
  }

  function submit(questionnaire: Questionnaire, answers: Answer[], transcript: ConversationMessage[]) {
    const action = status.data?.actionRequired
    if (
      requestId &&
      phase === 'questions' &&
      action?.type === 'submit_requirements_answers' &&
      action.roundId === questionnaire.roundId
    ) {
      run({
        kind: 'answers',
        requestId,
        roundId: questionnaire.roundId,
        version: action.requirementsVersion,
        answers,
        transcript,
      })
    }
  }

  function confirm() {
    const snapshot = status.data
    if (!requestId || phase !== 'brief' || !snapshot) return
    const action = snapshot.actionRequired
    if (action?.type !== 'confirm_requirements') return
    const { title, subject, primaryGoal } = snapshot.requirements.draftBrief
    run({
      kind: 'confirm',
      requestId,
      version: action.requirementsVersion,
      briefSummary: `Brief proposé · ${title || subject || 'Formation'}${primaryGoal ? `\n${primaryGoal}` : ''}`,
    })
  }

  const pendingCommand = mutation.isPending ? mutation.variables.command : undefined
  const showCommandError =
    mutation.isError &&
    (mutation.variables.command.kind === 'start' ||
      (status.data?.actionRequired?.requirementsVersion === mutation.variables.command.version &&
        (phase === 'questions' || phase === 'brief')))

  return {
    requestId,
    phase,
    messages,
    status,
    result,
    pendingCommand,
    commandError: showCommandError ? mutation.error : null,
    start,
    submit,
    confirm,
  }
}

function phaseFromSnapshot(snapshot: GenerationSnapshot | undefined, accepted?: AcceptedAction): Phase {
  if (!snapshot) return 'analysis'
  if (snapshot.analysis?.decision === 'out_of_scope' || snapshot.requirements.status === 'out_of_scope') {
    return 'out-of-scope'
  }
  switch (snapshot.pipelineStatus) {
    case 'completed':
      return 'completed'
    case 'failed':
      return 'failed'
    case 'partial':
      return 'partial'
  }
  if (accepted && snapshot.requirements.version <= accepted.version) {
    return accepted.kind === 'confirm' ? 'generation' : 'analysis'
  }
  if (snapshot.pipelineStatus === 'awaiting_clarification') {
    const { actionRequired, requirements } = snapshot
    if (actionRequired?.type === 'confirm_requirements') return 'brief'
    if (
      actionRequired?.type === 'submit_requirements_answers' &&
      requirements.currentQuestionnaire?.roundId === actionRequired.roundId
    ) {
      return 'questions'
    }
    return 'unavailable'
  }
  return snapshot.confirmedBrief ? 'generation' : 'analysis'
}
