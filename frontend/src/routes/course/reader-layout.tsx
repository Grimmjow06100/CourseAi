import { Link, Outlet, useParams } from '@tanstack/react-router'
import { ChevronLeft, List } from 'lucide-react'
import { CourseOutline } from '@/features/course-reader/components/course-outline'
import { useCourse } from '@/features/course-reader/hooks/use-course'
import { lessonOfQuiz } from '@/features/course-reader/model/course'
import { AppShell } from '../layout/app-shell'
import { MainNavigation } from '../layout/main-navigation'
import { useProduct } from '../layout/product-context'
import { ReadProblem } from '../problem'
import { TargetLink } from './target-link'

/** The outline takes the place of the site navigation while a course is being read. */
export function ReaderLayout() {
  const { courseId, lessonId, quizId } = useParams({ strict: false })
  const { courses } = useProduct()
  const course = useCourse(courses, courseId ?? '')

  if (!course.data) {
    return (
      <AppShell title="Course AI" navigationLabel="Navigation principale" navigation={<MainNavigation />}>
        <div className="mx-auto max-w-3xl px-4 py-6 sm:px-6 lg:py-10">
          {course.isError ? (
            <ReadProblem error={course.error} retry={() => void course.refetch()} />
          ) : (
            <p role="status">Chargement de la formation…</p>
          )}
        </div>
      </AppShell>
    )
  }

  const { id, title } = course.data
  const currentId = lessonId ?? (quizId && (lessonOfQuiz(course.data, quizId)?.id ?? quizId))
  return (
    <AppShell
      title={title}
      icon={List}
      navigationLabel="Sommaire de la formation"
      navigation={
        <div className="grid gap-4">
          <Link
            to="/"
            className="flex min-h-10 items-center gap-2 rounded-md px-2.5 text-sm outline-none hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50"
          >
            <ChevronLeft className="size-4 text-muted-foreground" aria-hidden="true" />
            Mes formations
          </Link>
          <CourseOutline
            course={course.data}
            title={
              <Link
                to="/courses/$courseId"
                params={{ courseId: id }}
                className="rounded-sm underline-offset-4 outline-none hover:underline focus-visible:ring-[3px] focus-visible:ring-ring/50"
              >
                {title}
              </Link>
            }
            currentId={currentId}
            renderItem={(target, item) => <TargetLink courseId={id} target={target} {...item} />}
          />
        </div>
      }
    >
      <div className="mx-auto w-full max-w-3xl px-4 py-6 sm:px-6 lg:py-10">
        <Outlet />
      </div>
    </AppShell>
  )
}
