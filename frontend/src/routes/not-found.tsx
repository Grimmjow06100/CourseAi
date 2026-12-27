import { NotFoundMessage } from './problem'

export function NotFoundRoute() {
  return (
    <main className="mx-auto max-w-xl px-6 py-16">
      <NotFoundMessage />
    </main>
  )
}
