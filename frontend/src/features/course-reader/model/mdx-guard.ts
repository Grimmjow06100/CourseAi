import type { Root, RootContent } from 'mdast'
import { defaultSchema } from 'rehype-sanitize'
import type { Options as SanitizeSchema } from 'rehype-sanitize'
import remarkGfm from 'remark-gfm'
import remarkMdx from 'remark-mdx'
import remarkParse from 'remark-parse'
import { unified } from 'unified'
import type { MdxCatalog } from './course'

type CatalogComponent = MdxCatalog['components'][number]
type MdxElement = Extract<RootContent, { type: 'mdxJsxFlowElement' }>

/** Markdown elements a lesson may produce. Images and raw HTML are not among them. */
const markdownTags = [
  'a',
  'blockquote',
  'br',
  'code',
  'del',
  'em',
  'h2',
  'h3',
  'h4',
  'hr',
  'input',
  'li',
  'ol',
  'p',
  'pre',
  'strong',
  'table',
  'tbody',
  'td',
  'th',
  'thead',
  'tr',
  'ul',
]

/** Element name of a catalogue component once in the HTML tree. */
export function componentTag(name: string) {
  return `cai-${name.toLowerCase()}`
}

/**
 * Remark plugin. The content is never evaluated: any script, expression or component outside the
 * catalogue rejects the whole document, which is then shown as plain Markdown.
 */
export function mdxGuard(catalog: MdxCatalog) {
  const components = new Map(catalog.components.map((component) => [component.name, component]))

  function guard(node: Root | RootContent) {
    switch (node.type) {
      case 'mdxjsEsm':
      case 'mdxFlowExpression':
      case 'mdxTextExpression':
      case 'mdxJsxTextElement':
        throw new Error(`forbidden MDX node ${node.type}`)
      case 'mdxJsxFlowElement': {
        const component = node.name ? components.get(node.name) : undefined
        if (!component) throw new Error('component outside the catalogue')
        node.data = {
          ...node.data,
          hName: componentTag(component.name),
          hProperties: acceptedAttributes(node, component),
        }
      }
    }
    if ('children' in node) node.children.forEach(guard)
  }

  return guard
}

function acceptedAttributes(node: MdxElement, component: CatalogComponent) {
  const accepted: Record<string, string> = {}
  for (const attribute of node.attributes) {
    if (attribute.type !== 'mdxJsxAttribute' || typeof attribute.value !== 'string') {
      throw new Error('forbidden MDX attribute')
    }
    const { name, value } = attribute
    const rule = component.attrs?.find((candidate) => candidate.name === name)
    if (rule && (!rule.values?.length || rule.values.includes(value))) accepted[name] = value
  }
  return accepted
}

/** Allow-list applied to the HTML tree, whatever the previous steps let through. */
export function sanitizeSchema(catalog: MdxCatalog): SanitizeSchema {
  const attributes = Object.fromEntries(
    catalog.components.map((component) => [
      componentTag(component.name),
      (component.attrs ?? []).map((attribute) => attribute.name),
    ]),
  )
  return {
    ...defaultSchema,
    tagNames: [...markdownTags, ...Object.keys(attributes)],
    attributes: { ...defaultSchema.attributes, ...attributes },
    protocols: { href: ['https'] },
  }
}

/** Returns why a lesson cannot be shown as MDX, or null when it can. */
export function mdxProblem(content: string, catalog: MdxCatalog) {
  try {
    const processor = unified().use(remarkParse).use(remarkGfm).use(remarkMdx).use(mdxGuard, catalog)
    processor.runSync(processor.parse(content))
    return null
  } catch (error) {
    return error instanceof Error ? error.message : 'invalid MDX'
  }
}
