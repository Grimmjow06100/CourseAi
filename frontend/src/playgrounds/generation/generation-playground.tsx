import { useEffect, useRef, useState } from 'react'
import {
  ArrowDownRight,
  ArrowUp,
  BookOpen,
  Check,
  Code2,
  Container,
  GitBranch,
  MessageCircle,
  Plus,
  Sparkles,
  X,
} from 'lucide-react'
import type { SubmitEvent } from 'react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { requestErrorMessage } from '@/shared/api/api-client'
import { ChatBubble } from './chat-bubble'
import { BriefReview, CompletedPreview } from './generation-brief'
import type { GenerationTransport } from './generation-transport'
import { generationPrompt } from './questionnaire'
import { QuestionnaireChat } from './questionnaire-chat'
import { useGenerationConversation } from './use-generation-conversation'
import './generation-playground.css'

interface PlaygroundProps {
  source: 'mock' | 'api'
  transport: GenerationTransport
  restart: () => void
  openCourse: (courseId: string) => void
}

const examples = [
  {
    title: 'Apprendre Docker',
    prompt: 'Je veux apprendre Docker pour conteneuriser et lancer mes applications en local.',
    icon: Container,
  },
  {
    title: 'Prendre en main Git',
    prompt: 'Je veux une formation sur Git pour collaborer en équipe et gérer mes branches.',
    icon: GitBranch,
  },
  {
    title: 'Créer une API Go',
    prompt: 'Je veux apprendre à construire et tester une API REST en Go.',
    icon: Code2,
  },
]

const milestones = ['Décrire le besoin', 'Préciser le besoin', 'Valider le brief', 'Générer la formation']

type Conversation = ReturnType<typeof useGenerationConversation>
type Phase = Conversation['phase']

const phaseLabels: Record<Phase, string> = {
  prompt: 'Prêt à démarrer',
  analysis: 'Analyse du besoin',
  questions: 'Questionnaire en cours',
  finalizing: 'Finalisation du brief',
  brief: 'Brief à valider',
  generation: 'Génération en cours',
  completed: 'Formation prête',
  partial: 'Formation partielle',
  failed: 'Génération interrompue',
  'out-of-scope': 'Demande hors périmètre',
  cancelled: 'Demande annulée',
  unavailable: 'État à actualiser',
}

export function GenerationPlayground({ source, transport, restart, openCourse }: PlaygroundProps) {
  const conversation = useGenerationConversation(transport, source === 'mock' ? 350 : 2500)
  const { phase, requestId, status, commandError, pendingCommand } = conversation
  const [draft, setDraft] = useState('')
  const [promptError, setPromptError] = useState('')
  const editor = useRef<HTMLTextAreaElement>(null)
  const scroller = useRef<HTMLDivElement>(null)
  const feed = useRef<HTMLDivElement>(null)
  const pinnedToBottom = useRef(true)

  useEffect(() => {
    const viewport = scroller.current
    const content = feed.current
    if (!viewport || !content || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(() => {
      if (pinnedToBottom.current) viewport.scrollTop = viewport.scrollHeight
    })
    observer.observe(content)
    return () => observer.disconnect()
  }, [])

  function chooseExample(prompt: string) {
    setDraft(prompt)
    setPromptError('')
    editor.current?.focus()
  }

  function send(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    const parsed = generationPrompt.safeParse(draft)
    if (!parsed.success) {
      setPromptError(parsed.error.issues[0]?.message ?? 'Vérifie ta demande.')
      return
    }
    setPromptError('')
    pinnedToBottom.current = true
    conversation.start(parsed.data)
  }

  const requestStarted = Boolean(requestId) || pendingCommand?.kind === 'start'
  const milestone = currentMilestone(phase, Boolean(status.data?.confirmedBrief))

  return (
    <div className="gen-layout">
      <Card className="gen-chat gap-0 py-0" role="region" aria-label="Conversation de génération">
        <header className="gen-chat-header">
          <div className="gen-chat-identity">
            <span className="gen-assistant-mark" aria-hidden="true">
              <Sparkles size={23} strokeWidth={1.8} />
            </span>
            <div>
              <h2>Assistant de formation</h2>
              <p className="gen-chat-status" role="status">
                <span
                  aria-hidden="true"
                  className={`gen-state-dot${phase === 'completed' ? ' gen-state-dot--success' : ''}`}
                />
                {phaseLabels[phase]}
              </p>
            </div>
          </div>
          <div className="flex flex-none items-center gap-2">
            {conversation.canCancel && (
              <Button
                type="button"
                variant="ghost"
                size="sm"
                onClick={conversation.cancel}
                disabled={Boolean(pendingCommand)}
              >
                <X size={16} aria-hidden="true" />
                Annuler
              </Button>
            )}
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="gen-restart"
              aria-label="Nouvelle conversation"
              title="Nouvelle conversation"
              onClick={restart}
              disabled={Boolean(pendingCommand)}
            >
              <Plus size={17} aria-hidden="true" />
              <span>Nouvelle conversation</span>
            </Button>
          </div>
        </header>

        <div
          ref={scroller}
          className="gen-scroll"
          role="region"
          aria-label="Messages de la conversation"
          tabIndex={0}
          onScroll={(event) => {
            const { scrollHeight, scrollTop, clientHeight } = event.currentTarget
            pinnedToBottom.current = scrollHeight - scrollTop - clientHeight < 72
          }}
        >
          <div ref={feed} className="gen-feed">
            <ChatBubble>
              <p className="gen-bubble-title">Bonjour ! Quel sujet veux-tu apprendre ?</p>
              <p>
                Décris la formation que tu imagines. Précise ton projet, ton contexte et ton niveau. Je te
                poserai ensuite une seule série de questions, si besoin.
              </p>
            </ChatBubble>

            {conversation.messages.map((message) => (
              <ChatBubble key={message.id} role={message.role}>
                <p>{message.text}</p>
              </ChatBubble>
            ))}
            {pendingCommand?.kind === 'start' && (
              <ChatBubble role="learner">
                <p>{pendingCommand.prompt}</p>
              </ChatBubble>
            )}

            <ConversationStep conversation={conversation} openCourse={openCourse} />
            {commandError && <ChatError message={requestErrorMessage(commandError)} />}
          </div>
        </div>

        {phase === 'prompt' && (
          <footer className="gen-composer-wrap">
            <form onSubmit={send} className="gen-composer">
              <Label className="sr-only" htmlFor="generation-prompt">
                Ta demande de formation
              </Label>
              <Textarea
                id="generation-prompt"
                className="field-sizing-fixed shadow-none focus-visible:ring-0 dark:bg-transparent"
                ref={editor}
                value={draft}
                rows={2}
                placeholder="Ex. Je veux apprendre Docker pour déployer mes applications…"
                disabled={Boolean(pendingCommand)}
                aria-describedby={promptError ? 'generation-prompt-error' : 'generation-prompt-hint'}
                aria-invalid={Boolean(promptError)}
                onChange={(event) => {
                  setDraft(event.currentTarget.value)
                  setPromptError('')
                }}
                onKeyDown={(event) => {
                  if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
                    event.preventDefault()
                    if (draft.trim() && !pendingCommand) event.currentTarget.form?.requestSubmit()
                  }
                }}
              />
              <Button
                type="submit"
                size="icon-lg"
                aria-label="Envoyer ma demande"
                disabled={!draft.trim() || Boolean(pendingCommand)}
              >
                <ArrowUp className="size-5" strokeWidth={2.2} aria-hidden="true" />
              </Button>
            </form>
            {promptError ? (
              <Alert id="generation-prompt-error" variant="destructive" className="mt-2 py-2">
                <AlertDescription>{promptError}</AlertDescription>
              </Alert>
            ) : (
              <p className="gen-composer-hint" id="generation-prompt-hint">
                Entrée pour envoyer <span aria-hidden="true">·</span> Maj + Entrée pour un saut de ligne
              </p>
            )}
          </footer>
        )}
      </Card>

      <aside className="gen-aside" aria-label="Progression et exemples">
        <Card className="gen-side-card gap-0" role="region" aria-labelledby="generation-milestones">
          <div className="gen-side-title">
            <span className="gen-side-icon" aria-hidden="true">
              <BookOpen size={18} />
            </span>
            <h2 id="generation-milestones">Ton parcours</h2>
          </div>
          <ol className="gen-steps">
            {milestones.map((label, index) => (
              <li
                key={label}
                aria-current={index === milestone ? 'step' : undefined}
                className={
                  index === milestone ? 'gen-step-current' : index < milestone ? 'gen-step-done' : undefined
                }
              >
                <span className="gen-step-number" aria-hidden="true">
                  {index < milestone ? <Check size={14} /> : index + 1}
                </span>
                <span>
                  {label}
                  {index < milestone && <span className="sr-only"> (terminé)</span>}
                </span>
              </li>
            ))}
          </ol>
        </Card>
        {!requestStarted && (
          <Card className="gen-side-card gap-0" role="region" aria-labelledby="generation-examples">
            <div className="gen-side-title">
              <span className="gen-side-icon gen-side-icon--examples" aria-hidden="true">
                <MessageCircle size={18} />
              </span>
              <h2 id="generation-examples">Exemples de demande</h2>
            </div>
            <ul className="gen-examples">
              {examples.map(({ title, prompt, icon: Icon }) => (
                <li key={title}>
                  <Button
                    type="button"
                    variant="outline"
                    className="h-10 w-full justify-start"
                    onClick={() => chooseExample(prompt)}
                  >
                    <Icon size={17} aria-hidden="true" />
                    <span>{title}</span>
                    <ArrowDownRight className="ml-auto" size={15} aria-hidden="true" />
                  </Button>
                </li>
              ))}
            </ul>
          </Card>
        )}
      </aside>
    </div>
  )
}

function ConversationStep({
  conversation,
  openCourse,
}: {
  conversation: Conversation
  openCourse: (courseId: string) => void
}) {
  const { phase, status, result, pendingCommand } = conversation
  if (status.isError) {
    return <ChatError message={requestErrorMessage(status.error)} retry={() => void status.refetch()} />
  }
  const snapshot = status.data
  switch (phase) {
    case 'prompt':
      return pendingCommand?.kind === 'start' ? <AssistantWaiting text="Envoi de la demande…" /> : null
    case 'analysis':
      return <AssistantWaiting text="J’analyse ta demande et prépare la suite…" />
    case 'finalizing':
      return <AssistantWaiting text="Merci. Je finalise ton brief…" />
    case 'generation':
      return <AssistantWaiting text="Le brief est validé. Je prépare ta formation…" />
    case 'questions': {
      const current = snapshot?.requirements.questionnaire
      return current ? (
        <QuestionnaireChat
          key={snapshot.requirements.version}
          questionnaire={current}
          busy={pendingCommand?.kind === 'answers'}
          submit={conversation.submit}
        />
      ) : null
    }
    case 'brief':
      return snapshot ? (
        <ChatBubble>
          <BriefReview
            requirements={snapshot.requirements}
            warning={snapshot.analysis?.warningMessage ?? null}
            busy={pendingCommand?.kind === 'confirm'}
            confirm={conversation.confirm}
          />
        </ChatBubble>
      ) : null
    case 'completed':
      if (result.isError) {
        return <ChatError message={requestErrorMessage(result.error)} retry={() => void result.refetch()} />
      }
      return result.data ? (
        <ChatBubble>
          <CompletedPreview course={result.data} open={openCourse} />
        </ChatBubble>
      ) : (
        <AssistantWaiting text="Je récupère l’aperçu de la formation…" />
      )
    case 'out-of-scope':
      return (
        <ChatBubble>
          <p className="gen-bubble-title">Cette demande est hors périmètre.</p>
          <p>
            {snapshot?.analysis?.outOfScopeReason ?? 'Essaie un sujet de formation lié à l’informatique.'}
          </p>
        </ChatBubble>
      )
    case 'cancelled':
      return (
        <ChatBubble>
          <p className="gen-bubble-title">La demande est annulée.</p>
          <p>Tu peux démarrer une nouvelle conversation quand tu veux.</p>
        </ChatBubble>
      )
    case 'partial':
      return (
        <ChatBubble>
          <p className="gen-bubble-title">La formation est partielle.</p>
          <p>{snapshot?.failureMessage ?? 'Une partie du contenu a été générée.'}</p>
        </ChatBubble>
      )
    case 'failed':
      return (
        <ChatBubble>
          <p className="gen-bubble-title">La génération s’est arrêtée.</p>
          <p>{snapshot?.failureMessage ?? 'Tu peux démarrer une nouvelle conversation.'}</p>
        </ChatBubble>
      )
    case 'unavailable':
      return <ChatError message="La prochaine étape est indisponible." retry={() => void status.refetch()} />
  }
}

function AssistantWaiting({ text }: { text: string }) {
  return (
    <ChatBubble>
      <p className="gen-waiting" role="status">
        <span aria-hidden="true" className="gen-pulse">
          <i />
          <i />
          <i />
        </span>
        {text}
      </p>
    </ChatBubble>
  )
}

function ChatError({ message, retry }: { message: string; retry?: () => void }) {
  return (
    <ChatBubble>
      <Alert variant="destructive">
        <AlertDescription>
          <p>{message}</p>
          {retry && (
            <Button type="button" variant="link" className="h-auto p-0 text-current" onClick={retry}>
              Réessayer
            </Button>
          )}
        </AlertDescription>
      </Alert>
    </ChatBubble>
  )
}

function currentMilestone(phase: Phase, confirmed: boolean) {
  if (phase === 'prompt') return 0
  if (phase === 'completed') return 4
  if (phase === 'brief') return 2
  if (phase === 'generation' || phase === 'partial' || confirmed) return 3
  return 1
}
