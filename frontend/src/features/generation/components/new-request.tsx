import { useRef, useState } from 'react'
import type { ReactNode, SubmitEvent } from 'react'
import { ArrowUp } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { ApiRequestError, requestErrorMessage } from '@/shared/api/api-client'
import { useStartGeneration } from '../hooks/use-generation'
import type { GenerationTransport } from '../hooks/use-generation'
import { generationPrompt } from '../model/questionnaire'
import { Steps } from './steps'

const examples = [
  {
    title: 'Apprendre Docker',
    prompt: 'Je veux apprendre Docker pour conteneuriser et lancer mes applications en local.',
  },
  {
    title: 'Prendre en main Git',
    prompt: 'Je veux une formation sur Git pour collaborer en équipe et gérer mes branches.',
  },
  {
    title: 'Créer une API Go',
    prompt: 'Je veux apprendre à construire et tester une API REST en Go.',
  },
]

export function NewRequest({
  transport,
  onStarted,
  requestsLink,
}: {
  transport: GenerationTransport
  onStarted: (requestId: string) => void
  /** Leads to the requests that count in the limit, when there is a page for them. */
  requestsLink?: ReactNode
}) {
  const start = useStartGeneration(transport)
  const [draft, setDraft] = useState('')
  const [invalid, setInvalid] = useState<string>()
  const editor = useRef<HTMLTextAreaElement>(null)

  function change(value: string) {
    setDraft(value)
    setInvalid(undefined)
  }

  function send(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault()
    if (start.isPending) return
    const parsed = generationPrompt.safeParse(draft)
    if (!parsed.success) {
      setInvalid(parsed.error.issues[0]?.message ?? 'Vérifie ta demande.')
      return
    }
    start.mutate(parsed.data, { onSuccess: onStarted })
  }

  const limited =
    start.error instanceof ApiRequestError && start.error.code === 'active_generation_limit_exceeded'

  return (
    <div className="grid gap-6">
      <Steps current={0} />
      <div className="grid gap-1.5 pt-2 sm:pt-6">
        <h1 className="text-2xl font-semibold tracking-tight">Que veux-tu apprendre ?</h1>
        <p className="text-muted-foreground">
          Décris ton projet, ton contexte et ton niveau. Je te poserai ensuite une seule série de questions,
          si besoin.
        </p>
      </div>

      {start.error && (
        <Alert variant={limited ? 'default' : 'destructive'}>
          <AlertDescription>
            <p>
              {requestErrorMessage(start.error)}
              {limited && ' Ton texte est conservé.'}
            </p>
            {limited && requestsLink}
          </AlertDescription>
        </Alert>
      )}

      <div className="grid gap-2.5">
        <form
          onSubmit={send}
          className="flex items-end gap-2 rounded-xl border bg-card p-2.5 focus-within:border-input"
        >
          <Label className="sr-only" htmlFor="generation-prompt">
            Ta demande de formation
          </Label>
          <Textarea
            id="generation-prompt"
            ref={editor}
            value={draft}
            rows={4}
            className="max-h-72 min-h-28 resize-none border-0 bg-transparent px-2 py-1.5 text-base shadow-none focus-visible:ring-0 md:text-base dark:bg-transparent"
            placeholder="Ex. Je suis développeur backend et je veux déployer mes services sur Kubernetes. Je connais Docker, mais pas les clusters."
            readOnly={start.isPending}
            aria-describedby={invalid ? 'generation-prompt-error' : 'generation-prompt-hint'}
            aria-invalid={Boolean(invalid)}
            onChange={(event) => change(event.currentTarget.value)}
            onKeyDown={(event) => {
              if (event.key !== 'Enter' || event.shiftKey || event.nativeEvent.isComposing) return
              event.preventDefault()
              event.currentTarget.form?.requestSubmit()
            }}
          />
          <Button
            type="submit"
            variant="brand"
            className="size-11 flex-none"
            aria-label="Envoyer ma demande"
            disabled={!draft.trim() || start.isPending}
          >
            <ArrowUp aria-hidden="true" />
          </Button>
        </form>
        {invalid ? (
          <p id="generation-prompt-error" role="alert" className="text-sm text-destructive">
            {invalid}
          </p>
        ) : (
          <p id="generation-prompt-hint" className="text-[0.8125rem] text-muted-foreground">
            Entrée pour envoyer, Maj + Entrée pour un saut de ligne
          </p>
        )}
        {start.isPending && (
          <p role="status" className="text-sm">
            Envoi de la demande…
          </p>
        )}
      </div>

      <section className="grid gap-2.5">
        <h2 className="text-sm font-medium text-muted-foreground">Ou pars d’un exemple</h2>
        <ul className="flex flex-wrap gap-2">
          {examples.map(({ title, prompt }) => (
            <li key={title}>
              <Button
                type="button"
                variant="outline"
                className="font-normal"
                disabled={start.isPending}
                onClick={() => {
                  change(prompt)
                  editor.current?.focus()
                }}
              >
                {title}
              </Button>
            </li>
          ))}
        </ul>
      </section>
    </div>
  )
}
