import type { Element, ElementContent } from 'hast'

export interface FileEntry {
  name: string
  comment: string
  directory: boolean
  children: FileEntry[]
}

/** Reads the nested list of a FileTree: "name/" is a directory, the text after "—" a comment. */
export function fileTree(node: Element | undefined): FileEntry[] {
  return elements(node?.children, 'ul').flatMap((list) =>
    elements(list.children, 'li').map((item) => {
      const [name = '', ...comment] = ownText(item).split('—')
      const label = name.trim()
      return {
        name: label,
        comment: comment.join('—').trim(),
        directory: label.endsWith('/'),
        children: fileTree(item),
      }
    }),
  )
}

function elements(nodes: ElementContent[] | undefined, tagName: string) {
  return (nodes ?? []).filter((node) => node.type === 'element').filter((node) => node.tagName === tagName)
}

function ownText(node: ElementContent): string {
  if (node.type === 'text') return node.value
  if (node.type !== 'element') return ''
  return node.children
    .filter((child) => child.type !== 'element' || child.tagName !== 'ul')
    .map(ownText)
    .join('')
}
