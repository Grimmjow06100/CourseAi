import type { MdxProps } from './mdx-props'

export function Definition({ term, children }: MdxProps<'term'>) {
  return (
    <dl className="grid gap-1 border-l-4 border-primary bg-card px-4 py-3">
      <dt className="font-semibold">{term}</dt>
      <dd>{children}</dd>
    </dl>
  )
}
