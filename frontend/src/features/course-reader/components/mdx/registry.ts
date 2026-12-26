import type { ComponentType } from 'react'
import { componentTag } from '../../model/mdx-guard'
import { Callout } from './callout'
import { Cons, Do, DoDont, Dont, Pros, ProsCons } from './comparison'
import { Definition } from './definition'
import { CheckPoint, Reveal } from './disclosure'
import { Exercise } from './exercise'
import { FileTree } from './file-tree'
import { Flashcard, Flashcards } from './flashcards'
import type { MdxProps } from './mdx-props'
import { Step, Steps } from './steps'
import { Variant, Variants } from './variants'

/**
 * Rendering of each catalogue component. An entry can only be removed once no stored lesson uses it,
 * whatever the active version of the catalogue.
 */
const components: Record<string, ComponentType<MdxProps>> = {
  Callout,
  Steps,
  Step,
  Tabs: Variants,
  Tab: Variant,
  Reveal,
  CheckPoint,
  Exercise,
  DoDont,
  Do,
  Dont,
  ProsCons,
  Pros,
  Cons,
  FileTree,
  Definition,
  Flashcards,
  Flashcard,
}

export const componentNames = Object.keys(components)

export const mdxComponents = Object.fromEntries(
  Object.entries(components).map(([name, component]) => [componentTag(name), component]),
)
