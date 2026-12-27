import { useCallback } from 'react'
import { Link, useParams } from '@tanstack/react-router'
import { ChevronLeft, ChevronRight, ClipboardCheck } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { LessonReader } from '@/features/course-reader/components/lesson-reader'
import { useCourse, useMdxCatalog } from '@/features/course-reader/hooks/use-course'
import { findLesson, isGenerating } from '@/features/course-reader/model/course'
import type { Course, Lesson } from '@/features/course-reader/model/course'
import { usePageTitle } from '@/shared/lib/use-page-title'
import { useProduct } from '../layout/product-context'
import { NotFoundMessage, ReadProblem } from '../problem'
import { TargetLink } from './target-link'

export function LessonRoute() {
  const { courseId, lessonId } = useParams({ from: '/product/reader/courses/$courseId/lessons/$lessonId' })
  const { courses } = useProduct()
  const course = useCourse(courses, courseId)
  const found = course.data && findLesson(course.data, lessonId)
  const catalog = useMdxCatalog(courses, found?.lesson.componentsVersion)
  usePageTitle(found?.lesson.title)
  const reportFallback = useCallback(
    (problem: string) => {
      console.warn('Lesson shown as plain Markdown:', problem)
      // The lesson stays readable, so a lost report is not worth a message.
      courses.recordMarkdownFallback(lessonId).catch(() => undefined)
    },
    [courses, lessonId],
  )

  // The layout already shows the state of the course itself.
  if (!course.data) return null
  if (!found) return <NotFoundMessage />
  if (catalog.isError) return <ReadProblem error={catalog.error} retry={() => void catalog.refetch()} />
  if (!catalog.data) return <p role="status">Chargement de la leçon…</p>

  const { module, lesson, previous, next } = found
  return (
    <div className="grid gap-8">
      <LessonReader
        key={lesson.id}
        lesson={lesson}
        position={`Module ${module.order} · Leçon ${lesson.order} sur ${module.lessons.length}`}
        catalog={catalog.data}
        missingContent={<MissingLesson course={course.data} />}
        onFallback={reportFallback}
      />
      <footer className="grid gap-4 border-t pt-6">
        {lesson.quizId && (
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="min-w-0 flex-[1_1_16rem]">
              <p className="font-semibold">{lesson.completed ? 'Leçon validée' : 'Prêt pour le quiz ?'}</p>
              <p className="text-sm text-muted-foreground">
                {lesson.completed
                  ? 'Tu peux refaire le quiz quand tu veux.'
                  : 'Réussir le quiz valide la leçon, sans limite de tentatives.'}
              </p>
            </div>
            <Button asChild variant={lesson.completed ? 'outline' : 'default'}>
              <TargetLink courseId={courseId} target={{ kind: 'quiz', quizId: lesson.quizId }}>
                <ClipboardCheck aria-hidden="true" />
                {lesson.completed ? 'Refaire le quiz de la leçon' : 'Passer le quiz de la leçon'}
              </TargetLink>
            </Button>
          </div>
        )}
        <nav aria-label="Leçons voisines" className="flex flex-wrap justify-between gap-2">
          <Neighbour courseId={courseId} lesson={previous} direction="previous" />
          <Neighbour courseId={courseId} lesson={next} direction="next" />
        </nav>
      </footer>
    </div>
  )
}

function MissingLesson({ course }: { course: Course }) {
  if (isGenerating(course)) {
    return (
      <p role="status">Cette leçon est en cours d’écriture. Elle s’affichera ici dès qu’elle sera prête.</p>
    )
  }
  return (
    <Alert variant="destructive">
      <AlertDescription>
        <p>Cette leçon n’a pas pu être écrite.</p>
        <Link
          to="/generations/$requestId"
          params={{ requestId: course.requestId }}
          className="font-medium underline underline-offset-4"
        >
          Voir la génération pour la relancer
        </Link>
      </AlertDescription>
    </Alert>
  )
}

function Neighbour({
  courseId,
  lesson,
  direction,
}: {
  courseId: string
  lesson: Lesson | undefined
  direction: 'previous' | 'next'
}) {
  if (!lesson) return <span />
  const previous = direction === 'previous'
  return (
    <Button asChild variant="ghost" className="h-auto min-h-11 max-w-full px-2 text-left whitespace-normal">
      <TargetLink courseId={courseId} target={{ kind: 'lesson', lessonId: lesson.id }}>
        {previous && <ChevronLeft aria-hidden="true" />}
        <span>
          <span className="sr-only">{previous ? 'Leçon précédente : ' : 'Leçon suivante : '}</span>
          {lesson.title}
        </span>
        {!previous && <ChevronRight aria-hidden="true" />}
      </TargetLink>
    </Button>
  )
}
