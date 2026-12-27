import { Link } from '@tanstack/react-router'
import { ArrowLeft } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { usePageTitle } from '@/shared/lib/use-page-title'

export function NotFoundRoute() {
  usePageTitle('Page introuvable')
  return (
    <main className="mx-auto grid max-w-xl justify-items-start gap-6 px-6 py-16">
      <div className="grid gap-1.5">
        <h1 className="text-2xl font-semibold tracking-tight">Page introuvable</h1>
        <p className="text-muted-foreground">Cette adresse n’existe pas, ou la formation a été supprimée.</p>
      </div>
      <Button asChild variant="outline">
        <Link to="/">
          <ArrowLeft aria-hidden="true" />
          Revenir à mes formations
        </Link>
      </Button>
    </main>
  )
}
