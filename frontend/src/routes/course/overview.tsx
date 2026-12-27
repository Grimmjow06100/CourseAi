import { Link, useParams } from '@tanstack/react-router'
import { ArrowRight, BookOpen, CircleCheck, ClipboardCheck, Clock, Lock } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Progress } from '@/components/ui/progress'
import { useCourse } from '@/features/course-reader/hooks/use-course'
import { durationText, isGenerating, nextStep } from '@/features/course-reader/model/course'
import type { Course, Lesson, Module, QuizState } from '@/features/course-reader/model/course'
import { languageLabels, levelRange } from '@/features/generation/model/labels'
import { usePageTitle } from '@/shared/lib/use-page-title'
import { useProduct } from '../layout/product-context'
import { ReadProblem } from '../problem'
import { TargetLink } from './target-link'

export function CourseOverviewRoute() {
  const { courseId } = useParams({ from: '/product/main/courses/$courseId' })
  const { courses } = useProduct()
  const course = useCourse(courses, courseId)
  usePageTitle(course.data?.title)

  if (course.data) return <CourseOverview course={course.data} />
  if (course.isError) return <ReadProblem error={course.error} retry={() => void course.refetch()} />
  return <p role="status">Chargement de la formation…</p>
}

function CourseOverview({ course }: { course: Course }) {
  const levels = levelRange(course.currentLevel, course.targetLevel)
  return (
    <article className="mx-auto grid max-w-3xl gap-8">
      <header className="grid gap-4">
        <div className="grid gap-1.5">
          <h1 className="text-2xl font-semibold tracking-tight">{course.title}</h1>
          <p className="text-muted-foreground">{course.synopsis}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          {levels && <Badge variant="outline">{levels}</Badge>}
          <Badge variant="outline">
            <Clock aria-hidden="true" />
            {durationText(course.estimatedMinutes)}
          </Badge>
          <Badge variant="outline">{languageLabels[course.language]}</Badge>
        </div>
      </header>

      <NextStepCard course={course} />

      <div className="grid gap-6 sm:grid-cols-2">
        <TextList title="Objectifs" items={course.goals} />
        <TextList title="Prérequis" items={course.prerequisites} />
      </div>

      {course.modules.map((module) => (
        <ModuleSection key={module.id} course={course} module={module} />
      ))}
      {course.quiz && (
        <div className="border-t pt-2">
          <QuizRow
            courseId={course.id}
            quiz={course.quiz}
            label="Quiz final"
            condition="Après les quiz précédents"
          />
        </div>
      )}
    </article>
  )
}

function NextStepCard({ course }: { course: Course }) {
  const step = nextStep(course)
  return (
    <section
      aria-label="Progression"
      className="flex flex-wrap items-center gap-x-6 gap-y-4 rounded-xl border bg-card p-5"
    >
      <div className="grid min-w-0 flex-[1_1_18rem] gap-2">
        <p>
          {step ? (
            <>
              Prochaine étape : <span className="font-semibold">{step.title}</span>
            </>
          ) : course.completed ? (
            <span className="font-semibold">Tu as terminé cette formation.</span>
          ) : isGenerating(course) ? (
            'Les prochaines leçons sont en cours d’écriture.'
          ) : (
            'La suite de cette formation n’a pas été écrite.'
          )}
        </p>
        <Progress aria-label="Progression" value={course.progressPercent} />
        <p className="text-sm text-muted-foreground">{course.progressPercent} % terminé</p>
      </div>
      {step && (
        <Button asChild>
          <TargetLink courseId={course.id} target={step.target}>
            {course.progressPercent > 0 ? 'Continuer' : 'Commencer'}
            <ArrowRight aria-hidden="true" />
          </TargetLink>
        </Button>
      )}
      {course.status !== 'completed' && (
        <Button asChild variant="outline">
          <Link to="/generations/$requestId" params={{ requestId: course.requestId }}>
            Voir la génération
          </Link>
        </Button>
      )}
    </section>
  )
}

function TextList({ title, items }: { title: string; items: string[] }) {
  if (!items.length) return null
  return (
    <section className="grid content-start gap-2">
      <h2 className="font-semibold">{title}</h2>
      <ul className="grid list-disc gap-1.5 pl-5 text-sm leading-relaxed">
        {items.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </section>
  )
}

const row = 'flex min-h-12 items-center gap-3 rounded-md px-2 py-1.5 outline-none'
const linkedRow = `${row} hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50`

function ModuleSection({ course, module }: { course: Course; module: Module }) {
  return (
    <section className="grid gap-2">
      <h2 className="text-lg font-semibold">
        {module.order}. {module.title}
      </h2>
      <ul className="divide-y border-t">
        {module.lessons.map((lesson) => (
          <li key={lesson.id}>
            <LessonRow course={course} lesson={lesson} />
          </li>
        ))}
        {module.quiz && (
          <li>
            <QuizRow
              courseId={course.id}
              quiz={module.quiz}
              label="Quiz du module"
              condition="Après les leçons du module"
            />
          </li>
        )}
      </ul>
    </section>
  )
}

function LessonRow({ course, lesson }: { course: Course; lesson: Lesson }) {
  const Icon = lesson.completed ? CircleCheck : BookOpen
  const missing = isGenerating(course) ? 'En cours d’écriture' : 'Non écrite'
  return (
    <TargetLink courseId={course.id} target={{ kind: 'lesson', lessonId: lesson.id }} className={linkedRow}>
      <Icon
        className={`size-4 flex-none ${lesson.completed ? 'text-success' : 'text-muted-foreground'}`}
        aria-hidden="true"
      />
      <span className="min-w-0 flex-1">
        {lesson.title}
        {lesson.completed && <span className="sr-only"> (terminé)</span>}
      </span>
      <span className="text-sm text-muted-foreground">
        {lesson.content === null ? missing : durationText(lesson.estimatedMinutes)}
      </span>
    </TargetLink>
  )
}

function QuizRow({
  courseId,
  quiz,
  label,
  condition,
}: {
  courseId: string
  quiz: QuizState
  label: string
  condition: string
}) {
  if (!quiz.unlocked) {
    return (
      <p className={`${row} text-muted-foreground`}>
        <Lock className="size-4 flex-none" aria-hidden="true" />
        <span className="min-w-0 flex-1">{label}</span>
        <span className="text-sm">{condition}</span>
      </p>
    )
  }
  const Icon = quiz.passed ? CircleCheck : ClipboardCheck
  return (
    <TargetLink courseId={courseId} target={{ kind: 'quiz', quizId: quiz.id }} className={linkedRow}>
      <Icon
        className={`size-4 flex-none ${quiz.passed ? 'text-success' : 'text-muted-foreground'}`}
        aria-hidden="true"
      />
      <span className="min-w-0 flex-1">{label}</span>
      <span className="text-sm text-muted-foreground">{quiz.passed ? 'Réussi' : 'À passer'}</span>
    </TargetLink>
  )
}
