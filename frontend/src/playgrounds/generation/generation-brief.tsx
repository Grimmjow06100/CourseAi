import { useId, useState } from 'react'
import { BookOpen, Check, ClipboardList, Plus, X } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { languageLabels, levelLabels } from '@/features/generation/model/labels'
import {
  briefEdits,
  briefOverrides,
  depthLabels,
  levelsAreOrdered,
  sourceLabel,
  technologyError,
} from './brief'
import type { BriefOverride, CoursePreview, Requirements } from './generation-transport'

export function BriefReview({
  requirements,
  warning,
  busy,
  confirm,
}: {
  requirements: Requirements
  warning: string | null
  busy: boolean
  confirm: (overrides: BriefOverride[]) => void
}) {
  const { draftBrief: brief, assumptions, conflicts } = requirements
  const [edits, setEdits] = useState(() => briefEdits(brief))
  const overrides = briefOverrides(brief, edits)
  const ordered = levelsAreOrdered(edits.currentLevel, edits.targetLevel)
  const corrected = new Set<string>(overrides.map((override) => override.fieldPath))
  const outstandingConflicts = conflicts.filter((conflict) => !conflict.resolved)
  const source = (path: string) => (corrected.has(path) ? 'modifié par toi' : sourceLabel(brief, path))
  const { learner, scope, assessment } = brief
  const audience = [learner.audience, learner.role, learner.context].filter((value) => value !== null)

  return (
    <div className="gen-review">
      <p className="gen-bubble-title">Voici le brief de ta formation</p>
      <p className="gen-subtle">
        Vérifie ces éléments avant de lancer la génération. Tu peux corriger les niveaux, la langue, la
        profondeur et les technologies.
      </p>
      <Card className="gen-review-card" role="region" aria-label="Brief de formation">
        <div className="gen-review-heading">
          <div className="gen-review-icon" aria-hidden="true">
            <ClipboardList size={19} />
          </div>
          <div>
            <h2>{brief.title || brief.subject || 'Brief de formation'}</h2>
            {brief.synopsis && <p className="gen-subtle">{brief.synopsis}</p>}
          </div>
        </div>

        <div className="gen-facts">
          <ChoiceField
            label="Niveau actuel"
            source={source('currentLevel')}
            value={edits.currentLevel}
            choices={levelLabels}
            change={(currentLevel) => setEdits({ ...edits, currentLevel })}
          />
          <ChoiceField
            label="Niveau visé"
            source={source('targetLevel')}
            value={edits.targetLevel}
            choices={levelLabels}
            change={(targetLevel) => setEdits({ ...edits, targetLevel })}
          />
          <ChoiceField
            label="Langue"
            source={source('language')}
            value={edits.language}
            choices={languageLabels}
            change={(language) => setEdits({ ...edits, language })}
          />
          <ChoiceField
            label="Profondeur"
            source={source('scope.depth')}
            value={edits.depth}
            choices={depthLabels}
            change={(depth) => setEdits({ ...edits, depth })}
          />
        </div>
        {!ordered && (
          <Alert variant="destructive" className="py-2">
            <AlertDescription>
              Le niveau visé ne peut pas être inférieur à ton niveau actuel.
            </AlertDescription>
          </Alert>
        )}

        <TextList title="Objectifs" source={source('goals')} items={brief.goals} />
        <TextList title="Pour qui" source={source('learner.context')} items={audience} />
        <TextList
          title="Expérience"
          source={source('learner.priorExperience')}
          items={learner.priorExperience}
        />
        <TextList
          title="Environnement"
          source={source('learner.setup')}
          items={learner.setup ? [learner.setup] : []}
        />
        <TextList title="Prérequis" source={source('prerequisites')} items={brief.prerequisites} />
        <TextList
          title="Sujets abordés"
          source={source('scope.includedTopics')}
          items={scope.includedTopics}
        />
        <TextList
          title="Sujets écartés"
          source={source('scope.excludedTopics')}
          items={scope.excludedTopics}
        />
        <TextList
          title="Critères de réussite"
          source={source('assessment.successCriteria')}
          items={assessment.successCriteria}
        />

        <TechnologyList
          title="Technologies exigées"
          source={source('scope.requiredTechnologies')}
          names={edits.requiredTechnologies.map((item) => item.name)}
          check={(name) => technologyError(edits, 'required', name)}
          add={(name) =>
            setEdits({
              ...edits,
              requiredTechnologies: [...edits.requiredTechnologies, { name, version: null, usage: null }],
            })
          }
          remove={(name) =>
            setEdits({
              ...edits,
              requiredTechnologies: edits.requiredTechnologies.filter((item) => item.name !== name),
            })
          }
        />
        <TechnologyList
          title="Technologies exclues"
          source={source('scope.forbiddenTechnologies')}
          names={edits.forbiddenTechnologies}
          check={(name) => technologyError(edits, 'forbidden', name)}
          add={(name) =>
            setEdits({ ...edits, forbiddenTechnologies: [...edits.forbiddenTechnologies, name] })
          }
          remove={(name) =>
            setEdits({
              ...edits,
              forbiddenTechnologies: edits.forbiddenTechnologies.filter((item) => item !== name),
            })
          }
        />

        <TextList
          title="Hypothèses"
          items={assumptions
            .filter((assumption) => !corrected.has(assumption.field))
            .map(({ value, reason }) => (reason ? `${value} (${reason})` : value))}
        />
        <TextList
          title="Points à vérifier"
          items={outstandingConflicts.map((conflict) => conflict.message)}
        />
      </Card>
      {warning && <p className="gen-subtle">{warning}</p>}
      <div className="gen-actions">
        <Button type="button" disabled={busy || !ordered} onClick={() => confirm(overrides)}>
          <Check size={17} aria-hidden="true" />
          {busy ? 'Validation du brief…' : 'Valider et lancer la génération'}
        </Button>
      </div>
    </div>
  )
}

function SourceBadge({ source }: { source: string | undefined }) {
  return source ? (
    <Badge variant="outline" className="font-normal text-muted-foreground">
      {source}
    </Badge>
  ) : null
}

function ChoiceField<Value extends string>({
  label,
  source,
  value,
  choices,
  change,
}: {
  label: string
  source: string | undefined
  value: Value | '' | 'unknown'
  choices: Record<Exclude<Value, '' | 'unknown'>, string>
  change: (value: Value) => void
}) {
  const id = useId()
  const known = value in choices
  return (
    <div className="grid content-start gap-1.5">
      <div className="flex flex-wrap items-center gap-1.5">
        <Label htmlFor={id}>{label}</Label>
        <SourceBadge source={source} />
      </div>
      <NativeSelect
        id={id}
        className="w-full"
        value={known ? value : ''}
        onChange={(event) => change(event.currentTarget.value as Value)}
      >
        {!known && (
          <NativeSelectOption value="" disabled>
            Non précisé
          </NativeSelectOption>
        )}
        {Object.entries<string>(choices).map(([choice, text]) => (
          <NativeSelectOption key={choice} value={choice}>
            {text}
          </NativeSelectOption>
        ))}
      </NativeSelect>
    </div>
  )
}

function TextList({ title, source, items }: { title: string; source?: string | undefined; items: string[] }) {
  if (!items.length) return null
  return (
    <div className="gen-review-list">
      <div className="flex flex-wrap items-center gap-1.5">
        <h3>{title}</h3>
        <SourceBadge source={source} />
      </div>
      <ul>
        {items.map((item, index) => (
          <li key={`${item}-${index}`}>{item}</li>
        ))}
      </ul>
    </div>
  )
}

function TechnologyList({
  title,
  source,
  names,
  check,
  add,
  remove,
}: {
  title: string
  source: string | undefined
  names: string[]
  check: (name: string) => string | undefined
  add: (name: string) => void
  remove: (name: string) => void
}) {
  const id = useId()
  const [draft, setDraft] = useState('')
  const [error, setError] = useState<string>()

  function submit() {
    const name = draft.trim()
    const problem = check(name)
    setError(problem)
    if (problem) return
    add(name)
    setDraft('')
  }

  return (
    <div className="grid gap-1.5" role="group" aria-label={title}>
      <div className="flex flex-wrap items-center gap-1.5">
        <Label htmlFor={id}>{title}</Label>
        <SourceBadge source={source} />
      </div>
      {names.length > 0 && (
        <ul className="flex flex-wrap gap-1.5">
          {names.map((name) => (
            <li key={name}>
              <Badge variant="secondary" className="pr-0.5">
                {name}
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="size-6 rounded-full"
                  aria-label={`Retirer ${name}`}
                  onClick={() => remove(name)}
                >
                  <X className="size-3" aria-hidden="true" />
                </Button>
              </Badge>
            </li>
          ))}
        </ul>
      )}
      <div className="flex gap-2">
        <Input
          id={id}
          value={draft}
          placeholder="Ajouter une technologie"
          aria-invalid={Boolean(error)}
          aria-describedby={error ? `${id}-error` : undefined}
          onChange={(event) => {
            setDraft(event.currentTarget.value)
            setError(undefined)
          }}
          onKeyDown={(event) => {
            if (event.key !== 'Enter' || event.nativeEvent.isComposing) return
            event.preventDefault()
            submit()
          }}
        />
        <Button
          type="button"
          variant="outline"
          size="icon"
          aria-label={`Ajouter à la liste ${title}`}
          disabled={!draft.trim()}
          onClick={submit}
        >
          <Plus size={16} aria-hidden="true" />
        </Button>
      </div>
      {error && (
        <p id={`${id}-error`} role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
    </div>
  )
}

export function CompletedPreview({
  course,
  open,
}: {
  course: CoursePreview
  open: (courseId: string) => void
}) {
  const modules = course.modules.toSorted((first, second) => first.order - second.order)

  return (
    <div className="gen-review">
      <p className="gen-bubble-title">Ta formation est prête.</p>
      <Card className="gen-review-card" role="region" aria-label="Aperçu de la formation">
        <div className="gen-review-heading">
          <div className="gen-review-icon gen-review-icon--success" aria-hidden="true">
            <BookOpen size={19} />
          </div>
          <div>
            <h2>{course.title}</h2>
            {course.synopsis && <p className="gen-subtle">{course.synopsis}</p>}
          </div>
        </div>
        {modules.length > 0 && (
          <div className="gen-module-preview">
            <h3>Modules</h3>
            <ol>
              {modules.map((module) => (
                <li key={module.id}>{module.title}</li>
              ))}
            </ol>
          </div>
        )}
      </Card>
      <div className="gen-actions">
        <Button type="button" onClick={() => open(course.id)}>
          <BookOpen size={17} aria-hidden="true" />
          Ouvrir la formation
        </Button>
      </div>
    </div>
  )
}
