import { BookOpen, Check, ClipboardList } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import type { Brief, CoursePreview, GenerationSnapshot } from './generation-transport'

const levels: Record<Brief['currentLevel'], string> = {
  '': '',
  unknown: '',
  beginner: 'Débutant',
  intermediate: 'Intermédiaire',
  advanced: 'Avancé',
  expert: 'Expert',
}

export function BriefReview({
  requirements,
  warning,
  busy,
  confirm,
}: {
  requirements: GenerationSnapshot['requirements']
  warning: string | null
  busy: boolean
  confirm: () => void
}) {
  const { draftBrief: brief, assumptions, conflicts } = requirements
  const facts = [
    { label: 'Sujet', value: brief.subject },
    { label: 'Objectif', value: brief.primaryGoal },
    { label: 'Niveau actuel', value: levels[brief.currentLevel] },
    { label: 'Niveau visé', value: levels[brief.targetLevel] },
    {
      label: 'Langue',
      value: brief.language === 'fr' ? 'Français' : brief.language === 'en' ? 'Anglais' : '',
    },
    { label: 'Durée d’une séance', value: minutesText(brief.schedule.sessionDurationMinutes) },
    { label: 'Temps par semaine', value: minutesText(brief.schedule.weeklyAvailabilityMinutes) },
  ].filter((fact) => fact.value)
  const outstandingConflicts = conflicts.filter((conflict) => !conflict.resolved)

  return (
    <div className="gen-review">
      <p className="gen-bubble-title">Voici le brief de ta formation</p>
      <p className="gen-subtle">Vérifie ces éléments avant de lancer la génération.</p>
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
        {facts.length > 0 && (
          <dl className="gen-facts">
            {facts.map((fact) => (
              <div key={fact.label}>
                <dt>{fact.label}</dt>
                <dd>{fact.value}</dd>
              </div>
            ))}
          </dl>
        )}
        {brief.scope.includedTopics.length > 0 && (
          <div className="gen-review-list">
            <h3>Sujets abordés</h3>
            <ul>
              {brief.scope.includedTopics.map((topic, index) => (
                <li key={`${topic}-${index}`}>{topic}</li>
              ))}
            </ul>
          </div>
        )}
        {assumptions.length > 0 && (
          <div className="gen-review-list">
            <h3>Hypothèses</h3>
            <ul>
              {assumptions.map((assumption, index) => (
                <li key={`${assumption.field}-${index}`}>
                  {assumption.value}
                  {assumption.reason && <span className="gen-subtle"> ({assumption.reason})</span>}
                </li>
              ))}
            </ul>
          </div>
        )}
        {outstandingConflicts.length > 0 && (
          <div className="gen-review-list">
            <h3>Points à vérifier</h3>
            <ul>
              {outstandingConflicts.map((conflict, index) => (
                <li key={`${conflict.message}-${index}`}>{conflict.message}</li>
              ))}
            </ul>
          </div>
        )}
      </Card>
      {warning && <p className="gen-subtle">{warning}</p>}
      <div className="gen-actions">
        <Button type="button" disabled={busy} onClick={confirm}>
          <Check size={17} aria-hidden="true" />
          {busy ? 'Validation du brief…' : 'Valider et lancer la génération'}
        </Button>
      </div>
    </div>
  )
}

export function CompletedPreview({ course }: { course: CoursePreview }) {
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
    </div>
  )
}

function minutesText(minutes: number) {
  return minutes > 0 ? `${minutes} min` : ''
}
