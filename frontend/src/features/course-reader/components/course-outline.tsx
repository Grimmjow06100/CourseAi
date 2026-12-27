import { BookOpen, CircleCheck, ClipboardCheck, Lock } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { cn } from '@/shared/lib/cn'
import type { Course, QuizState } from '../model/course'
import { durationText } from '../model/course'

export type OutlineTarget = { kind: 'lesson'; lessonId: string } | { kind: 'quiz'; quizId: string }

/** Order, locks and completion come from the server: nothing is recomputed here. */
export function CourseOutline({
  course,
  currentId,
  open,
}: {
  course: Course
  currentId: string | undefined
  open: (target: OutlineTarget) => void
}) {
  return (
    <nav aria-label="Sommaire de la formation" className="grid gap-5">
      <div className="grid gap-2">
        <h2 className="font-semibold">{course.title}</h2>
        <p className="text-sm text-muted-foreground">{durationText(course.estimatedMinutes)}</p>
        <progress
          className="h-1.5 w-full appearance-none overflow-hidden rounded-full bg-muted [&::-moz-progress-bar]:bg-brand [&::-webkit-progress-bar]:bg-muted [&::-webkit-progress-value]:bg-brand"
          aria-label="Progression"
          max={100}
          value={course.progressPercent}
        />
        <p className="text-sm">{course.progressPercent} % terminé</p>
      </div>
      <ol className="grid gap-5">
        {course.modules.map((module) => (
          <li key={module.id} className="grid gap-1.5">
            <h3 className="px-2 text-sm font-medium text-muted-foreground">
              {module.order}. {module.title}
              {module.completed && <span className="sr-only"> (terminé)</span>}
            </h3>
            <ul className="grid gap-1">
              {module.lessons.map((lesson) => (
                <li key={lesson.id}>
                  <OutlineButton
                    icon={BookOpen}
                    label={lesson.title}
                    done={lesson.completed}
                    current={lesson.id === currentId}
                    open={() => open({ kind: 'lesson', lessonId: lesson.id })}
                  />
                </li>
              ))}
              {module.quiz && (
                <li>
                  <QuizButton label="Quiz du module" quiz={module.quiz} currentId={currentId} open={open} />
                </li>
              )}
            </ul>
          </li>
        ))}
      </ol>
      {course.quiz && (
        <div className="border-t pt-4">
          <QuizButton label="Quiz final" quiz={course.quiz} currentId={currentId} open={open} />
        </div>
      )}
    </nav>
  )
}

function QuizButton({
  label,
  quiz,
  currentId,
  open,
}: {
  label: string
  quiz: QuizState
  currentId: string | undefined
  open: (target: OutlineTarget) => void
}) {
  return (
    <OutlineButton
      icon={quiz.unlocked ? ClipboardCheck : Lock}
      label={label}
      done={quiz.passed}
      locked={!quiz.unlocked}
      current={quiz.id === currentId}
      open={() => open({ kind: 'quiz', quizId: quiz.id })}
    />
  )
}

function OutlineButton({
  icon: Icon,
  label,
  done,
  locked = false,
  current,
  open,
}: {
  icon: LucideIcon
  label: string
  done: boolean
  locked?: boolean
  current: boolean
  open: () => void
}) {
  return (
    <Button
      type="button"
      variant="ghost"
      aria-current={current ? 'page' : undefined}
      disabled={locked}
      onClick={open}
      className={cn(
        'h-auto w-full justify-start px-2 py-1.5 text-left font-normal whitespace-normal',
        current && 'bg-accent font-medium text-accent-foreground',
      )}
    >
      <Icon className="flex-none" aria-hidden="true" />
      <span className="min-w-0 flex-1">
        {label}
        {locked && <span className="sr-only"> (verrouillé)</span>}
        {done && <span className="sr-only"> (terminé)</span>}
      </span>
      {done && <CircleCheck className="flex-none text-success" aria-hidden="true" />}
    </Button>
  )
}
