import { useEffect, useRef, useState } from 'react'
import { skipToken, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { generationQueryKeys } from '@/shared/api/query-keys'
import { retryRead } from '@/shared/api/api-client'
import type { Answer, BriefOverride, GenerationSnapshot, GenerationTransport } from './generation-transport'

export interface ConversationMessage {
  id: string
  role: 'assistant' | 'learner'
  text: string
}

interface AcceptedAction {
  kind: 'answers' | 'confirm' | 'cancel'
  version: number
}

type Phase =
  | 'prompt'
  | 'analysis'
  | 'questions'
  | 'finalizing'
  | 'brief'
  | 'generation'
  | 'completed'
  | 'partial'
  | 'failed'
  | 'out-of-scope'
  | 'cancelled'
  | 'unavailable'

type Command =
  | { kind: 'start'; prompt: string; key: string }
  | {
      kind: 'answers'
      requestId: string
      version: number
      answers: Answer[]
      transcript: ConversationMessage[]
    }
  | {
      kind: 'confirm'
      requestId: string
      version: number
      overrides: BriefOverride[]
      briefSummary: string
    }
  | { kind: 'cancel'; requestId: string; version: number }

const waitingPhases = new Set<Phase>(['analysis', 'finalizing', 'generation'])

/** Until the brief is confirmed, the learner can drop the request. */
const cancellablePhases = new Set<Phase>(['analysis', 'questions', 'finalizing', 'brief'])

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
    retry: retryRead,
    refetchInterval: (query) => {
      if (query.state.status === 'error') return false
      const phase = phaseFromSnapshot(query.state.data, acceptedAction)
      return waitingPhases.has(phase) ? pollInterval : false
    },
  })
  const phase = requestId ? phaseFromSnapshot(status.data, acceptedAction) : 'prompt'
  const result = useQuery({
    queryKey: generationQueryKeys.result(requestId),
    queryFn:
      phase === 'completed' && requestId ? ({ signal }) => transport.result(requestId, signal) : skipToken,
    retry: retryRead,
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
            { requirementsVersion: command.version, answers: command.answers },
            signal,
          )
          return command.requestId
        case 'confirm':
          await transport.confirm(command.requestId, command.version, command.overrides, signal)
          return command.requestId
        case 'cancel':
          await transport.cancel(command.requestId, signal)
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
      } else if (command.kind === 'confirm') {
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

  function submit(answers: Answer[], transcript: ConversationMessage[]) {
    const action = status.data?.actionRequired
    if (requestId && phase === 'questions' && action?.type === 'submit_requirements_answers') {
      run({
        kind: 'answers',
        requestId,
        version: action.requirementsVersion,
        answers,
        transcript,
      })
    }
  }

  function confirm(overrides: BriefOverride[]) {
    const snapshot = status.data
    if (!requestId || phase !== 'brief' || !snapshot) return
    const action = snapshot.actionRequired
    if (action?.type !== 'confirm_requirements') return
    const { title, subject, goals } = snapshot.requirements.draftBrief
    const [mainGoal] = goals
    run({
      kind: 'confirm',
      requestId,
      version: action.requirementsVersion,
      overrides,
      briefSummary: `Brief proposé · ${title || subject || 'Formation'}${mainGoal ? `\n${mainGoal}` : ''}`,
    })
  }

  function cancel() {
    if (!requestId || !status.data || !cancellablePhases.has(phase)) return
    run({ kind: 'cancel', requestId, version: status.data.requirements.version })
  }

  const pendingCommand = mutation.isPending ? mutation.variables.command : undefined
  const showCommandError =
    mutation.isError &&
    (mutation.variables.command.kind === 'start' ||
      (status.data?.actionRequired?.requirementsVersion === mutation.variables.command.version &&
        (phase === 'questions' || phase === 'brief')) ||
      (mutation.variables.command.kind === 'cancel' && cancellablePhases.has(phase)))

  return {
    requestId,
    phase,
    messages,
    status,
    result,
    pendingCommand,
    commandError: showCommandError ? mutation.error : null,
    canCancel: Boolean(status.data) && cancellablePhases.has(phase),
    start,
    submit,
    confirm,
    cancel,
  }
}

function phaseFromSnapshot(snapshot: GenerationSnapshot | undefined, accepted?: AcceptedAction): Phase {
  if (!snapshot) return 'analysis'
  if (snapshot.analysis?.decision === 'out_of_scope' || snapshot.requirements.status === 'out_of_scope') {
    return 'out-of-scope'
  }
  if (snapshot.requirements.status === 'cancelled' || accepted?.kind === 'cancel') return 'cancelled'
  switch (snapshot.pipelineStatus) {
    case 'completed':
      return 'completed'
    case 'failed':
      return 'failed'
    case 'partial':
      return 'partial'
  }
  if (accepted && snapshot.requirements.version <= accepted.version) {
    return accepted.kind === 'confirm' ? 'generation' : 'finalizing'
  }
  if (snapshot.pipelineStatus === 'awaiting_clarification') {
    const { actionRequired, requirements } = snapshot
    if (actionRequired?.type === 'confirm_requirements') return 'brief'
    if (actionRequired?.type === 'submit_requirements_answers' && requirements.questionnaire) {
      return 'questions'
    }
    return 'unavailable'
  }
  if (snapshot.confirmedBrief) return 'generation'
  return snapshot.requirements.status === 'finalizing' ? 'finalizing' : 'analysis'
}
