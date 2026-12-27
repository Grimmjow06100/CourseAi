import { useState } from 'react'
import { Link, useBlocker, useNavigate, useParams } from '@tanstack/react-router'
import { useQueryClient } from '@tanstack/react-query'
import { ArrowRight, BookOpen } from 'lucide-react'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { useCourse } from '@/features/course-reader/hooks/use-course'
import { lessonOfQuiz, nextStep } from '@/features/course-reader/model/course'
import { QuizPanel } from '@/features/quiz/components/quiz-panel'
import { courseQueryKeys } from '@/shared/api/query-keys'
import { usePageTitle } from '@/shared/lib/use-page-title'
import { useProduct } from '../layout/product-context'
import { TargetLink } from './target-link'

export function QuizRoute() {
  const { courseId, quizId } = useParams({ from: '/product/reader/courses/$courseId/quizzes/$quizId' })
  return <QuizPage key={quizId} courseId={courseId} quizId={quizId} />
}

function QuizPage({ courseId, quizId }: { courseId: string; quizId: string }) {
  const { courses, quizzes } = useProduct()
  const client = useQueryClient()
  const navigate = useNavigate()
  const course = useCourse(courses, courseId)
  const [unsent, setUnsent] = useState(false)
  const lesson = course.data && lessonOfQuiz(course.data, quizId)
  usePageTitle(lesson ? `Quiz : ${lesson.title}` : 'Quiz')

  if (!course.data) return null
  const step = nextStep(course.data)

  return (
    <>
      <QuizPanel
        quizId={quizId}
        transport={quizzes}
        onStart={() => setUnsent(true)}
        onAttempt={() => {
          setUnsent(false)
          void client.invalidateQueries({ queryKey: courseQueryKeys.detail(courseId), exact: true })
        }}
        openLesson={(lessonId) =>
          void navigate({
            to: '/courses/$courseId/lessons/$lessonId',
            params: { courseId, lessonId },
          })
        }
        actions={(attempt) =>
          attempt?.passed
            ? // Until the course is read again, the next step can still be this very quiz.
              !course.isFetching &&
              (step ? (
                <Button asChild>
                  <TargetLink courseId={courseId} target={step.target}>
                    Continuer : {step.title}
                    <ArrowRight aria-hidden="true" />
                  </TargetLink>
                </Button>
              ) : (
                <Button asChild>
                  <Link to="/">Revenir à mes formations</Link>
                </Button>
              ))
            : lesson && (
                <Button asChild variant="ghost">
                  <TargetLink courseId={courseId} target={{ kind: 'lesson', lessonId: lesson.id }}>
                    <BookOpen aria-hidden="true" />
                    Revoir la leçon
                  </TargetLink>
                </Button>
              )
        }
      />
      <LeaveConfirmation enabled={unsent} />
    </>
  )
}

/** Answers only exist in this page until they are sent. */
function LeaveConfirmation({ enabled }: { enabled: boolean }) {
  const { status, proceed, reset } = useBlocker({
    shouldBlockFn: () => enabled,
    enableBeforeUnload: enabled,
    withResolver: true,
  })
  return (
    <AlertDialog open={status === 'blocked'} onOpenChange={(open) => !open && reset?.()}>
      <AlertDialogContent>
        <AlertDialogTitle>Quitter ce quiz ?</AlertDialogTitle>
        <AlertDialogDescription>
          Tes réponses ne sont pas encore envoyées. Si tu pars maintenant, il faudra recommencer.
        </AlertDialogDescription>
        <AlertDialogFooter>
          <AlertDialogCancel>Continuer le quiz</AlertDialogCancel>
          <AlertDialogAction onClick={() => proceed?.()}>Quitter</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
