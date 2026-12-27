import { useEffect, useRef, useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { ClipboardCheck } from 'lucide-react'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import type { CourseTransport } from '@/features/course-reader/api/course-api'
import { CourseOutline } from '@/features/course-reader/components/course-outline'
import { LessonReader } from '@/features/course-reader/components/lesson-reader'
import { useCourse, useMdxCatalog } from '@/features/course-reader/hooks/use-course'
import type { CourseTarget } from '@/features/course-reader/model/course'
import type { QuizTransport } from '@/features/quiz/api/quiz-api'
import { QuizPanel } from '@/features/quiz/components/quiz-panel'
import { requestErrorMessage } from '@/shared/api/api-client'
import { courseQueryKeys } from '@/shared/api/query-keys'

function reportFallback(problem: string) {
  console.warn('Lesson shown as plain Markdown:', problem)
}

export function CoursePlayground({
  courseId,
  transport,
}: {
  courseId: string
  transport: CourseTransport & QuizTransport
}) {
  const client = useQueryClient()
  const course = useCourse(transport, courseId)
  const [target, setTarget] = useState<CourseTarget>()
  const content = useRef<HTMLDivElement>(null)

  const lessons = course.data?.modules.flatMap((module) => module.lessons) ?? []
  const lesson =
    target?.kind === 'quiz'
      ? undefined
      : (lessons.find((candidate) => candidate.id === target?.lessonId) ?? lessons[0])
  const catalog = useMdxCatalog(transport, lesson?.componentsVersion)
  const currentId = target?.kind === 'quiz' ? target.quizId : lesson?.id

  useEffect(() => {
    if (!target) return
    content.current?.focus({ preventScroll: true })
    content.current?.scrollIntoView({ block: 'start' })
  }, [target])

  const error = course.error ?? catalog.error
  if (error) {
    return (
      <Alert variant="destructive">
        <AlertDescription>
          <p>{requestErrorMessage(error)}</p>
          <Button
            type="button"
            variant="link"
            className="h-auto p-0 text-current"
            onClick={() => void (course.error ? course.refetch() : catalog.refetch())}
          >
            Réessayer
          </Button>
        </AlertDescription>
      </Alert>
    )
  }
  if (!course.data) return <p role="status">Chargement de la formation…</p>

  const quizId = lesson?.quizId
  return (
    <div className="gen-course">
      <div className="gen-course-outline">
        <CourseOutline
          course={course.data}
          currentId={currentId}
          renderItem={(destination, item) => (
            <button type="button" onClick={() => setTarget(destination)} {...item} />
          )}
        />
      </div>
      <div ref={content} tabIndex={-1} className="gen-course-content">
        <div className="grid min-w-0 gap-8">
          {target?.kind === 'quiz' ? (
            <QuizPanel
              key={target.quizId}
              quizId={target.quizId}
              transport={transport}
              onAttempt={() =>
                void client.invalidateQueries({ queryKey: courseQueryKeys.detail(courseId), exact: true })
              }
              openLesson={(lessonId) => setTarget({ kind: 'lesson', lessonId })}
            />
          ) : lesson && catalog.data ? (
            <>
              <LessonReader
                key={lesson.id}
                lesson={lesson}
                catalog={catalog.data}
                missingContent={<p role="status">Cette leçon est en cours de rédaction.</p>}
                onFallback={reportFallback}
              />
              {quizId && (
                <div>
                  <Button type="button" onClick={() => setTarget({ kind: 'quiz', quizId })}>
                    <ClipboardCheck aria-hidden="true" />
                    {lesson.completed ? 'Refaire le quiz de la leçon' : 'Passer le quiz de la leçon'}
                  </Button>
                </div>
              )}
            </>
          ) : (
            <p role="status">Chargement de la leçon…</p>
          )}
        </div>
      </div>
    </div>
  )
}
