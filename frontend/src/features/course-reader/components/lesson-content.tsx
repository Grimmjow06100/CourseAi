import { useEffect, useMemo } from 'react'
import Markdown from 'react-markdown'
import type { Components } from 'react-markdown'
import rehypeSanitize from 'rehype-sanitize'
import remarkGfm from 'remark-gfm'
import remarkMdx from 'remark-mdx'
import type { MdxCatalog } from '../model/course'
import { mdxGuard, mdxProblem, sanitizeSchema } from '../model/mdx-guard'
import { CodeBlock } from './mdx/code-block'
import { mdxComponents } from './mdx/registry'

const markdownComponents: Components = {
  a: ({ href, children }) =>
    href ? (
      <a
        href={href}
        target="_blank"
        rel="noopener noreferrer nofollow"
        className="font-medium text-primary underline underline-offset-4"
      >
        {children}
      </a>
    ) : (
      // The sanitizer removed an address that is not https.
      <span>{children}</span>
    ),
  h2: ({ children }) => <h2 className="mt-6 text-2xl font-semibold tracking-tight">{children}</h2>,
  h3: ({ children }) => <h3 className="mt-4 text-xl font-semibold tracking-tight">{children}</h3>,
  h4: ({ children }) => <h4 className="mt-2 text-lg font-semibold">{children}</h4>,
  ul: ({ children }) => (
    <ul className="grid list-disc gap-1.5 pl-6 has-[input]:list-none has-[input]:pl-1">{children}</ul>
  ),
  ol: ({ children, start }) => (
    <ol start={start} className="grid list-decimal gap-1.5 pl-6">
      {children}
    </ol>
  ),
  li: ({ children }) => <li className="[&>ol]:mt-1.5 [&>p+*]:mt-3 [&>ul]:mt-1.5">{children}</li>,
  input: ({ checked }) => (
    <input
      type="checkbox"
      checked={checked}
      disabled
      aria-label={checked ? 'Fait' : 'À faire'}
      className="mr-2 align-middle"
    />
  ),
  blockquote: ({ children }) => (
    <blockquote className="border-l-4 pl-4 text-muted-foreground">{children}</blockquote>
  ),
  table: ({ children }) => (
    <div className="overflow-x-auto rounded-xl border" role="region" aria-label="Tableau" tabIndex={0}>
      <table className="w-full text-sm">{children}</table>
    </div>
  ),
  th: ({ children, style }) => (
    <th style={style} className="border-b bg-muted px-3 py-2 text-left font-semibold">
      {children}
    </th>
  ),
  td: ({ children, style }) => (
    <td style={style} className="border-b px-3 py-2 align-top">
      {children}
    </td>
  ),
  pre: CodeBlock,
  code: ({ children }) => (
    <code className="rounded bg-muted px-1.5 py-0.5 font-mono text-[0.9em] break-words">{children}</code>
  ),
  hr: () => <hr className="my-2" />,
}

export function LessonContent({
  content,
  catalog,
  onFallback,
}: {
  content: string
  catalog: MdxCatalog
  /** Told once per content when it is shown as plain Markdown, for the caller to report it. */
  onFallback?: ((problem: string) => void) | undefined
}) {
  const problem = useMemo(() => mdxProblem(content, catalog), [content, catalog])
  const schema = useMemo(() => sanitizeSchema(catalog), [catalog])

  useEffect(() => {
    if (problem) onFallback?.(problem)
  }, [problem, onFallback])

  return (
    <div className="grid min-w-0 gap-4 leading-relaxed [&>*]:min-w-0">
      <Markdown
        remarkPlugins={problem ? [remarkGfm] : [remarkGfm, remarkMdx, [mdxGuard, catalog]]}
        rehypePlugins={[[rehypeSanitize, schema]]}
        components={{ ...markdownComponents, ...mdxComponents }}
        skipHtml
      >
        {content}
      </Markdown>
    </div>
  )
}
