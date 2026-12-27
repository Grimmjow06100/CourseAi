import { Link, useParams } from '@tanstack/react-router'
import { Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { RequestView } from '@/features/generation/components/request-view'
import type { CourseLinkProps } from '@/features/generation/components/tracking-view'
import { usePageTitle } from '@/shared/lib/use-page-title'
import { useProduct } from '../layout/product-context'
import { ReadProblem } from '../problem'

export function GenerationRoute() {
  const { requestId } = useParams({ from: '/product/main/generations/$requestId' })
  const { generations } = useProduct()
  usePageTitle('Génération')

  return (
    <div className="mx-auto max-w-3xl">
      <RequestView
        key={requestId}
        transport={generations}
        requestId={requestId}
        CourseLink={CourseLink}
        newRequest={
          <Button asChild>
            <Link to="/generate">
              <Plus aria-hidden="true" />
              Nouvelle formation
            </Link>
          </Button>
        }
        problem={(error, retry) => <ReadProblem error={error} retry={retry} />}
      />
    </div>
  )
}

function CourseLink({ courseId, lessonId, ...props }: CourseLinkProps) {
  return lessonId ? (
    <Link to="/courses/$courseId/lessons/$lessonId" params={{ courseId, lessonId }} {...props} />
  ) : (
    <Link to="/courses/$courseId" params={{ courseId }} {...props} />
  )
}
