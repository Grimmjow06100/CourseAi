import { childComponents } from './mdx-props'
import type { MdxProps } from './mdx-props'

export function Steps({ children }: MdxProps) {
  return (
    <ol className="grid">
      {childComponents(children).map((step, index) => (
        <li key={step.key} className="group grid grid-cols-[auto_minmax(0,1fr)] gap-x-4">
          <div className="flex flex-col items-center" aria-hidden="true">
            <span className="grid size-8 flex-none place-items-center rounded-full bg-primary text-sm font-semibold text-primary-foreground">
              {index + 1}
            </span>
            <span className="w-px flex-1 bg-border group-last:hidden" />
          </div>
          {step}
        </li>
      ))}
    </ol>
  )
}

export function Step({ title, children }: MdxProps<'title'>) {
  return (
    <div className="grid min-w-0 gap-3 pt-1 pb-6">
      <p className="font-semibold">{title}</p>
      {children}
    </div>
  )
}
