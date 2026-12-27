import { useEffect, useId, useState, useSyncExternalStore } from 'react'
import { HighlightedCode } from './code-block'

function followTheme(notify: () => void) {
  const observer = new MutationObserver(notify)
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ['class'] })
  return () => observer.disconnect()
}

const isDark = () => document.documentElement.classList.contains('dark')

const lightColors = {
  background: '#ffffff',
  primaryColor: '#f3f1ea',
  primaryTextColor: '#1f1e1b',
  primaryBorderColor: '#8a877b',
  lineColor: '#625f56',
}
const darkColors = {
  background: '#30302e',
  primaryColor: '#3a3936',
  primaryTextColor: '#f5f4ee',
  primaryBorderColor: '#858277',
  lineColor: '#b5b2a6',
}

/** The library is only downloaded for a lesson that contains a diagram. */
async function drawDiagram(id: string, source: string, dark: boolean) {
  const { default: mermaid } = await import('mermaid')
  mermaid.initialize({
    startOnLoad: false,
    securityLevel: 'strict',
    theme: 'base',
    themeVariables: { darkMode: dark, ...(dark ? darkColors : lightColors) },
  })
  const { svg } = await mermaid.render(id, source)
  return svg
}

export function MermaidDiagram({ source }: { source: string }) {
  const id = `diagram-${useId().replace(/\W/g, '')}`
  const dark = useSyncExternalStore(followTheme, isDark)
  const [drawing, setDrawing] = useState<{ svg: string } | { failed: true }>()

  useEffect(() => {
    let current = true
    drawDiagram(id, source, dark).then(
      (svg) => {
        if (current) setDrawing({ svg })
      },
      () => {
        if (current) setDrawing({ failed: true })
      },
    )
    return () => {
      current = false
    }
  }, [id, source, dark])

  if (drawing && 'failed' in drawing) return <HighlightedCode code={source} language="mermaid" />
  return (
    <figure className="overflow-x-auto rounded-xl border bg-card p-4">
      {drawing ? (
        <div
          role="img"
          aria-label="Diagramme"
          className="flex justify-center"
          dangerouslySetInnerHTML={{ __html: drawing.svg }}
        />
      ) : (
        <p role="status" className="text-sm text-muted-foreground">
          Chargement du diagramme…
        </p>
      )}
    </figure>
  )
}
