import { Link, useNavigate } from '@tanstack/react-router'
import { NewRequest } from '@/features/generation/components/new-request'
import { usePageTitle } from '@/shared/lib/use-page-title'
import { useProduct } from '../layout/product-context'

export function NewGenerationRoute() {
  const { generations } = useProduct()
  const navigate = useNavigate()
  usePageTitle('Nouvelle formation')

  return (
    <div className="mx-auto max-w-3xl">
      <NewRequest
        transport={generations}
        onStarted={(requestId) => void navigate({ to: '/generations/$requestId', params: { requestId } })}
        requestsLink={
          <Link to="/" className="font-medium text-foreground underline underline-offset-4">
            Voir mes demandes
          </Link>
        }
      />
    </div>
  )
}
