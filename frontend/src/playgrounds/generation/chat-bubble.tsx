import { Sparkles } from 'lucide-react'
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
      {role === 'assistant' && (
        <div className="gen-avatar" aria-hidden="true">
          <Sparkles size={16} />
        </div>
      )}
      <div className="gen-bubble">{children}</div>
    </article>
  )
}
