import { BookOpen, CircleCheck, ClipboardCheck, Lock } from 'lucide-react'
import type { ReactNode } from 'react'
import type { LucideIcon } from 'lucide-react'
import { buttonVariants } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { cn } from '@/shared/lib/cn'
import type { Course, CourseTarget, QuizState } from '../model/course'
import { durationText } from '../model/course'

export interface OutlineItemProps {
  className: string
  'aria-current': 'page' | undefined
  children: ReactNode
}

/** The caller chooses the element that opens a target: a link in the site, a button in the workbench. */
type RenderItem = (target: CourseTarget, item: OutlineItemProps) => ReactNode

/** Order, locks and completion come from the server: nothing is recomputed here. */
export function CourseOutline({
  course,
  title = course.title,
  currentId,
  renderItem,
}: {
  course: Course
  title?: ReactNode
  currentId: string | undefined
  renderItem: RenderItem
}) {
  return (
    <nav aria-label="Sommaire de la formation" className="grid gap-5">
      <div className="grid gap-2">
        <h2 className="font-semibold">{title}</h2>
        <Progress aria-label="Progression" value={course.progressPercent} />
        <p className="text-sm text-muted-foreground">
          {course.progressPercent} % terminé · {durationText(course.estimatedMinutes)}
        </p>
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
                  <OutlineItem
                    icon={BookOpen}
                    label={lesson.title}
                    done={lesson.completed}
                    current={lesson.id === currentId}
                    render={(item) => renderItem({ kind: 'lesson', lessonId: lesson.id }, item)}
                  />
                </li>
              ))}
              {module.quiz && (
                <li>
                  <QuizItem
                    label="Quiz du module"
                    quiz={module.quiz}
                    currentId={currentId}
                    renderItem={renderItem}
                  />
                </li>
              )}
            </ul>
          </li>
        ))}
      </ol>
      {course.quiz && (
        <div className="border-t pt-4">
          <QuizItem label="Quiz final" quiz={course.quiz} currentId={currentId} renderItem={renderItem} />
        </div>
      )}
    </nav>
  )
}

function QuizItem({
  label,
  quiz,
  currentId,
  renderItem,
}: {
  label: string
  quiz: QuizState
  currentId: string | undefined
  renderItem: RenderItem
}) {
  return (
    <OutlineItem
      icon={quiz.unlocked ? ClipboardCheck : Lock}
      label={label}
      done={quiz.passed}
      locked={!quiz.unlocked}
      current={quiz.id === currentId}
      render={(item) => renderItem({ kind: 'quiz', quizId: quiz.id }, item)}
    />
  )
}

function OutlineItem({
  icon: Icon,
  label,
  done,
  locked = false,
  current,
  render,
}: {
  icon: LucideIcon
  label: string
  done: boolean
  locked?: boolean
  current: boolean
  render: (item: OutlineItemProps) => ReactNode
}) {
  const className = cn(
    buttonVariants({ variant: 'ghost' }),
    'h-auto min-h-9 w-full justify-start px-2 py-1.5 text-left font-normal whitespace-normal',
    current && 'bg-accent font-medium text-accent-foreground',
  )
  const children = (
    <>
      <Icon className="flex-none text-muted-foreground" aria-hidden="true" />
      <span className="min-w-0 flex-1">
        {label}
        {locked && <span className="sr-only"> (verrouillé)</span>}
        {done && <span className="sr-only"> (terminé)</span>}
      </span>
      {done && <CircleCheck className="flex-none text-success" aria-hidden="true" />}
    </>
  )
  if (locked) {
    return (
      <button type="button" disabled className={className}>
        {children}
      </button>
    )
  }
  return render({ className, 'aria-current': current ? 'page' : undefined, children })
}
