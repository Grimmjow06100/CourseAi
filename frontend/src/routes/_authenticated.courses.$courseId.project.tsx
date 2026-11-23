import { createFileRoute } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import { useCourse } from '@/features/catalog/api'
import { FinalProject } from '@/features/course-reader/final-project'
import { getErrorMessage } from '@/shared/api/error-message'
import { ErrorState, LoadingState } from '@/shared/ui/feedback'

function FinalProjectPage() {
  const { courseId } = Route.useParams()
  const { t } = useTranslation()
  const course = useCourse(courseId)
  if (course.isLoading) return <LoadingState label={t('common.loading')} />
  if (!course.data)
    return (
      <ErrorState
        title={t('errors.generic')}
        description={getErrorMessage(course.error, t)}
        onRetry={() => void course.refetch()}
      />
    )
  return <FinalProject course={course.data} />
}

export const Route = createFileRoute('/_authenticated/courses/$courseId/project')({
  component: FinalProjectPage,
})
