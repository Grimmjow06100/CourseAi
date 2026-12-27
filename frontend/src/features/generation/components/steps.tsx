import { Check } from 'lucide-react'

const steps = ['Décrire le besoin', 'Préciser le besoin', 'Valider le brief', 'Générer la formation']

/** `current` can be past the last step, once the course is ready. */
export function Steps({ current }: { current: number }) {
  return (
    <div className="border-b pb-4 text-[0.8125rem]">
      {current < steps.length && (
        <p className="text-muted-foreground sm:hidden">
          Étape {current + 1} sur {steps.length} ·{' '}
          <span className="font-semibold text-foreground">{steps[current]}</span>
        </p>
      )}
      <ol
        aria-label="Étapes"
        className={`flex-wrap gap-x-6 gap-y-2 sm:flex ${current < steps.length ? 'hidden' : 'flex'}`}
      >
        {steps.map((label, index) => (
          <li
            key={label}
            aria-current={index === current ? 'step' : undefined}
            className={`flex items-center gap-2 ${index === current ? 'font-semibold' : 'text-muted-foreground'}`}
          >
            <span aria-hidden="true" className="grid size-4 flex-none place-items-center">
              {index < current ? (
                <Check className="size-3.5 text-success" />
              ) : (
                <span
                  className={`size-3 rounded-full ${index === current ? 'border-4 border-brand' : 'border-[1.5px] border-input'}`}
                />
              )}
            </span>
            {label}
            {index < current && <span className="sr-only"> (terminé)</span>}
          </li>
        ))}
      </ol>
    </div>
  )
}
