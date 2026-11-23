import { Link } from '@tanstack/react-router'
import { ArrowLeft, Flag } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import type { Course } from '@/shared/api/types'
import { Markdown } from '@/shared/ui/markdown'
import { ReaderLayout } from './reader-layout'

export function FinalProject({ course }: { course: Course }) {
  const { t } = useTranslation()
  const lastLesson = course.modules.flatMap((module) => module.lessons).at(-1)
  return (
    <ReaderLayout course={course}>
      <header className="border-b border-border pb-6">
        <p className="mb-4 flex items-center gap-2 text-sm text-muted-foreground">
          <Flag className="size-4" />
          {t('course.finalProject')}
        </p>
        <h1 className="break-words text-2xl font-semibold sm:text-3xl">
          {course.finalProjectTitle ?? t('course.finalProject')}
        </h1>
      </header>
      <div className="space-y-8 py-8">
        {course.finalProjectDescription ? (
          <Markdown>{course.finalProjectDescription}</Markdown>
        ) : (
          <p className="text-sm text-muted-foreground">{t('learning.projectUnavailable')}</p>
        )}
        {course.finalProjectConstraints.length ? (
          <section>
            <h2 className="mb-4 text-lg font-semibold">{t('learning.constraints')}</h2>
            <ul className="list-disc space-y-3 pl-5 text-sm leading-6">
              {course.finalProjectConstraints.map((constraint) => (
                <li key={constraint}>{constraint}</li>
              ))}
            </ul>
          </section>
        ) : null}
      </div>
      {lastLesson ? (
        <nav aria-label={t('course.curriculum')} className="border-t border-border pt-6">
          <Button asChild variant="outline" className="max-w-full">
            <Link
              to="/courses/$courseId/lessons/$lessonId"
              params={{ courseId: course.id, lessonId: lastLesson.id }}
            >
              <ArrowLeft className="size-4 shrink-0" />
              <span className="truncate">{lastLesson.title}</span>
            </Link>
          </Button>
        </nav>
      ) : null}
    </ReaderLayout>
  )
}
