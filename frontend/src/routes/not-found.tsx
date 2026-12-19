import { Link } from '@tanstack/react-router'

export function NotFoundRoute() {
  return (
    <main className="mx-auto max-w-xl px-6 py-16">
      <h1 className="text-xl font-semibold">Page introuvable</h1>
      <Link to="/" className="mt-4 inline-block underline">
        Retour à l’accueil
      </Link>
    </main>
  )
}
