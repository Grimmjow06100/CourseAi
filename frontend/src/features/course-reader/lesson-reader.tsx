import { Link } from '@tanstack/react-router'
import { ArrowLeft, ArrowRight, BookOpen, CheckCircle2, Clock3 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { Course, Lesson } from '@/shared/api/types'
import { formatDuration } from '@/shared/lib/format'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Markdown } from '@/shared/ui/markdown'
import { useCompleteLesson, useLesson, useLessonSolutions } from '@/features/catalog/api'
import { useGenerationTracking } from '@/features/generation/tracking-api'
import { OperationStatus } from '@/features/generation/tracking-operation'
import { ApiErrorNotice } from '@/shared/ui/api-error-notice'
import { LessonActivities } from './lesson-activities'
import { ReaderLayout } from './reader-layout'

export function LessonReader({ course, initialLesson }: { course: Course; initialLesson: Lesson }) {
  const { t, i18n } = useTranslation()
  const [solutionsEnabled, setSolutionsEnabled] = useState(false)
  const completeLesson = useCompleteLesson(course.id)
  const lessonQuery = useLesson(initialLesson.id)
  const lesson = lessonQuery.data ?? initialLesson
  const solutions = useLessonSolutions(lesson.id, solutionsEnabled)
  const flatLessons = course.modules.flatMap((module) => module.lessons)
  const index = flatLessons.findIndex((item) => item.id === lesson.id)
  const previous = index > 0 ? flatLessons[index - 1] : undefined
  const next = index >= 0 ? flatLessons[index + 1] : undefined
  const tracking = useGenerationTracking(course.requestId)
  const operation = tracking.data?.operations.find(
    (item) => item.kind === 'lesson_content' && item.targetId === lesson.id,
  )

  return (
    <ReaderLayout course={course} lessonId={lesson.id}>
      <header className="border-b border-border pb-6">
        <p className="mb-4 text-xs text-muted-foreground">
          {t('design.lessonPosition', { current: index + 1, total: flatLessons.length })}
        </p>
        <div className="flex flex-wrap items-center gap-3 text-xs text-muted-foreground">
          <span>{t(`lesson.type.${lesson.type}`)}</span>
          <span className="flex items-center gap-1">
            <Clock3 className="size-3.5" />
            {formatDuration(lesson.estimatedDurationMinutes, i18n.language)}
          </span>
        </div>
        <h1 className="mt-3 break-words text-2xl font-semibold leading-tight sm:text-3xl">{lesson.title}</h1>
        <p className="mt-5 border-l-2 border-border pl-4 text-sm leading-6 text-muted-foreground">
          <strong className="font-medium text-foreground">{t('lesson.objective')} :</strong>{' '}
          {lesson.learningGoal}
        </p>
      </header>
      {lesson.hasContent ? (
        <div className="py-8">
          {lesson.contentMarkdown ? <Markdown>{lesson.contentMarkdown}</Markdown> : null}
          <ApiErrorNotice
            error={solutionsEnabled ? solutions.error : null}
            onRetry={() => void solutions.refetch()}
          />
          <LessonActivities
            exercises={lesson.exercises}
            quizzes={lesson.quizzes}
            solutions={solutionsEnabled ? solutions.data : undefined}
            onReveal={() => {
              setSolutionsEnabled(true)
              if (solutionsEnabled && solutions.isError) void solutions.refetch()
            }}
            loading={solutionsEnabled && solutions.isFetching}
          />
        </div>
      ) : (
        <Card className="my-8">
          <CardContent className="flex flex-col items-center gap-4 py-6 text-center">
            <BookOpen className="size-6 text-muted-foreground" />
            <p className="text-sm text-muted-foreground">{t('lesson.unavailable')}</p>
            {operation ? <OperationStatus status={operation.status} /> : null}
            <Button asChild variant="outline">
              <Link to="/generations/$requestId" params={{ requestId: course.requestId }}>
                {t('tracking.openTracking')}
              </Link>
            </Button>
          </CardContent>
        </Card>
      )}
      <ApiErrorNotice
        error={lessonQuery.error ?? tracking.error}
        onRetry={() => {
          void lessonQuery.refetch()
          void tracking.refetch()
        }}
      />
      {lesson.hasContent ? (
        <div className="mt-6 border-t border-border pt-6">
          <Button
            variant={lesson.completed ? 'outline' : 'brand'}
            disabled={lesson.completed || completeLesson.isPending}
            onClick={() => completeLesson.mutate(lesson.id)}
          >
            <CheckCircle2 className="size-4" />
            {t(
              lesson.completed
                ? 'learning.lessonCompleted'
                : completeLesson.isPending
                  ? 'common.loading'
                  : 'learning.completeLesson',
            )}
          </Button>
          <p role="status" className="mt-2 text-sm text-muted-foreground">
            {lesson.completed ? t('learning.saved') : null}
          </p>
          <ApiErrorNotice error={completeLesson.error} onRetry={() => completeLesson.mutate(lesson.id)} />
        </div>
      ) : null}
      {!next && !course.finalProjectTitle ? (
        <div className="mt-8 border-t border-border pt-5">
          <p className="mb-3 text-sm text-muted-foreground">{t('design.endLesson')}</p>
          <Button asChild variant="outline">
            <Link to="/courses/$courseId" params={{ courseId: course.id }}>
              {t('design.backCurriculum')}
              <ArrowRight className="size-4" />
            </Link>
          </Button>
        </div>
      ) : null}
      <nav
        aria-label={t('course.curriculum')}
        className="mt-10 grid grid-cols-1 gap-3 border-t border-border pt-6 sm:grid-cols-2"
      >
        {previous ? (
          <Button asChild variant="outline" className="min-w-0 justify-start">
            <Link
              to="/courses/$courseId/lessons/$lessonId"
              params={{ courseId: course.id, lessonId: previous.id }}
            >
              <ArrowLeft className="size-4 shrink-0" />
              <span className="truncate">{previous.title}</span>
            </Link>
          </Button>
        ) : (
          <span />
        )}
        {next ? (
          <Button asChild variant="outline" className="min-w-0 justify-end">
            <Link
              to="/courses/$courseId/lessons/$lessonId"
              params={{ courseId: course.id, lessonId: next.id }}
            >
              <span className="truncate">{next.title}</span>
              <ArrowRight className="size-4 shrink-0" />
            </Link>
          </Button>
        ) : course.finalProjectTitle ? (
          <Button asChild variant="outline" className="min-w-0 justify-end">
            <Link to="/courses/$courseId/project" params={{ courseId: course.id }}>
              {t('course.finalProject')}
              <ArrowRight className="size-4 shrink-0" />
            </Link>
          </Button>
        ) : null}
      </nav>
    </ReaderLayout>
  )
}
