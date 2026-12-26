import { Children, isValidElement } from 'react'
import type { ReactElement, ReactNode } from 'react'
import type { ExtraProps } from 'react-markdown'

/** Attributes stay optional: the guard drops any value outside the catalogue. */
export type MdxProps<Attribute extends string = never> = ExtraProps & {
  children?: ReactNode
} & Partial<Record<Attribute, string>>

/** Child components of a container, without the line breaks between them. */
export function childComponents(children: ReactNode) {
  return Children.toArray(children).filter(
    (child): child is ReactElement<MdxProps<'title' | 'label' | 'front'>> => isValidElement(child),
  )
}
