import { useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { Highlight } from 'prism-react-renderer'
import type { PrismTheme } from 'prism-react-renderer'
import { Button } from '@/components/ui/button'
import { MermaidDiagram } from './mermaid-diagram'
import type { MdxProps } from './mdx-props'

/** The colors are CSS tokens, so the code follows the light and dark themes. */
const codeTheme: PrismTheme = {
  plain: {},
  styles: [
    {
      types: ['comment', 'prolog', 'cdata'],
      style: { color: 'var(--muted-foreground)', fontStyle: 'italic' },
    },
    { types: ['keyword', 'atrule', 'tag', 'important'], style: { color: 'var(--code-keyword)' } },
    { types: ['string', 'char', 'attr-value', 'inserted'], style: { color: 'var(--code-string)' } },
    { types: ['number', 'boolean', 'constant', 'deleted'], style: { color: 'var(--code-value)' } },
    { types: ['function', 'class-name', 'property', 'attr-name'], style: { color: 'var(--code-name)' } },
  ],
}

/** Fenced code. The language comes from the class name set by the Markdown parser. */
export function CodeBlock({ node }: MdxProps) {
  const code = node?.children.find((child) => child.type === 'element')
  const text = code?.children.find((child) => child.type === 'text')?.value.replace(/\n$/, '') ?? ''
  const classes = Array.isArray(code?.properties.className) ? code.properties.className : []
  const language =
    classes
      .map(String)
      .find((name) => name.startsWith('language-'))
      ?.slice(9) ?? 'text'

  // An init directive could loosen the diagram settings: it is shown as text.
  if (language === 'mermaid' && !text.includes('%%{')) return <MermaidDiagram source={text} />
  return <HighlightedCode code={text} language={language} />
}

export function HighlightedCode({ code, language }: { code: string; language: string }) {
  const [copied, setCopied] = useState(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(code)
      setCopied(true)
    } catch {
      setCopied(false)
    }
  }

  return (
    <div className="min-w-0 overflow-hidden rounded-xl border bg-code">
      <div className="flex items-center justify-between py-1 pr-1 pl-4 text-xs text-muted-foreground">
        <span>{language}</span>
        <Button type="button" variant="ghost" size="sm" className="text-xs" onClick={() => void copy()}>
          {copied ? <Check aria-hidden="true" /> : <Copy aria-hidden="true" />}
          {copied ? 'Copié' : 'Copier'}
        </Button>
      </div>
      <Highlight code={code} language={language} theme={codeTheme}>
        {({ tokens, getLineProps, getTokenProps }) => (
          <pre
            tabIndex={0}
            aria-label={`Code ${language}`}
            className="overflow-x-auto px-4 pt-1 pb-4 font-mono text-sm leading-relaxed"
          >
            <code>
              {tokens.map((line, lineIndex) => (
                <span key={lineIndex} {...getLineProps({ line })} className="block min-h-[1lh]">
                  {line.map((token, tokenIndex) => (
                    <span key={tokenIndex} {...getTokenProps({ token })} />
                  ))}
                </span>
              ))}
            </code>
          </pre>
        )}
      </Highlight>
    </div>
  )
}
