import type { ReactNode } from 'react'

export function ChatBubble({
  role = 'assistant',
  children,
}: {
  role?: 'assistant' | 'learner'
  children: ReactNode
}) {
  return (
    <article
      className={`gen-message gen-message--${role}`}
      aria-label={role === 'assistant' ? 'Assistant' : 'Toi'}
    >
      <div className="gen-bubble">{children}</div>
    </article>
  )
}
