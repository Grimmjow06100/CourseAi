import { Link } from '@tanstack/react-router'
import { ArrowLeft, BookOpen, CheckCircle2, Flag, List } from 'lucide-react'
import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type { Course } from '@/shared/api/types'
import { cn } from '@/shared/lib/cn'
import { Button } from '@/components/ui/button'
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet'
import { CourseProgress } from '@/features/catalog/course-progress'

function CurriculumNav({
  course,
  lessonId,
  onNavigate,
}: {
  course: Course
  lessonId?: string | undefined
  onNavigate?: () => void
}) {
  const { t } = useTranslation()
  return (
    <nav aria-label={t('course.curriculum')} className="space-y-6">
      {course.modules.map((module) => (
        <section key={module.id}>
          <h2 className="mb-2 px-2 text-xs font-semibold text-muted-foreground">
            {module.order}. {module.title}
            {module.completed ? (
              <CheckCircle2 aria-label={t('learning.moduleCompleted')} className="ml-2 inline size-3.5" />
            ) : null}
          </h2>
          <div className="space-y-1">
            {module.lessons.map((lesson) => (
              <Link
                key={lesson.id}
                to="/courses/$courseId/lessons/$lessonId"
                params={{ courseId: course.id, lessonId: lesson.id }}
                onClick={onNavigate}
                aria-current={lesson.id === lessonId ? 'page' : undefined}
                className={cn(
                  'flex min-h-11 items-start gap-2 rounded-md px-2 py-3 text-sm text-muted-foreground hover:bg-muted hover:text-foreground',
                  lesson.id === lessonId && 'bg-muted font-medium text-foreground',
                )}
              >
                {lesson.completed ? (
                  <CheckCircle2
                    aria-label={t('learning.lessonCompleted')}
                    className="mt-0.5 size-4 shrink-0 text-primary"
                  />
                ) : (
                  <BookOpen className="mt-0.5 size-4 shrink-0" />
                )}
                <span className="min-w-0 break-words">
                  {lesson.order}. {lesson.title}
                  {!lesson.hasContent ? (
                    <span className="mt-1 block text-xs font-normal">{t('design.planned')}</span>
                  ) : null}
                </span>
              </Link>
            ))}
          </div>
        </section>
      ))}
      {course.finalProjectTitle ? (
        <Link
          to="/courses/$courseId/project"
          params={{ courseId: course.id }}
          onClick={onNavigate}
          aria-current={!lessonId ? 'page' : undefined}
          className={cn(
            'flex min-h-11 items-start gap-2 border-t border-border px-2 py-4 text-sm hover:bg-muted',
            !lessonId && 'bg-muted font-medium',
          )}
        >
          <Flag className="mt-0.5 size-4 shrink-0" />
          <span>
            {t('course.finalProject')}
            <span className="mt-1 block text-xs text-muted-foreground">{course.finalProjectTitle}</span>
          </span>
        </Link>
      ) : null}
    </nav>
  )
}

export function ReaderLayout({
  course,
  lessonId,
  children,
}: {
  course: Course
  lessonId?: string
  children: ReactNode
}) {
  const { t } = useTranslation()
  const [drawerOpen, setDrawerOpen] = useState(false)
  const [curriculumOpen, setCurriculumOpen] = useState(true)
  return (
    <div className={cn('grid gap-8', curriculumOpen && 'xl:grid-cols-[220px_minmax(0,1fr)]')}>
      <aside
        id="lesson-curriculum"
        className={cn(
          'sticky top-20 hidden h-[calc(100dvh-6rem)] overflow-y-auto border-r border-border pr-4',
          curriculumOpen && 'xl:block',
        )}
      >
        <Button
          asChild
          variant="ghost"
          className="mb-5 h-auto w-full justify-start whitespace-normal text-left"
        >
          <Link to="/courses/$courseId" params={{ courseId: course.id }}>
            <ArrowLeft className="size-4 shrink-0" />
            {course.title}
          </Link>
        </Button>
        <CourseProgress course={course} />
        <CurriculumNav course={course} lessonId={lessonId} />
      </aside>
      <article className="min-w-0">
        <div className="mb-4 hidden xl:flex">
          <Button
            variant="ghost"
            size="sm"
            aria-expanded={curriculumOpen}
            aria-controls="lesson-curriculum"
            onClick={() => setCurriculumOpen((open) => !open)}
          >
            <List className="size-4" />
            {t(curriculumOpen ? 'course.hideCurriculum' : 'course.showCurriculum')}
          </Button>
        </div>
        <div className="mb-6 flex items-center justify-between gap-2 xl:hidden">
          <Button asChild variant="ghost" size="sm">
            <Link to="/courses/$courseId" params={{ courseId: course.id }}>
              <ArrowLeft className="size-4" />
              {t('common.back')}
            </Link>
          </Button>
          <Sheet open={drawerOpen} onOpenChange={setDrawerOpen}>
            <SheetTrigger asChild>
              <Button variant="outline" size="sm">
                <List className="size-4" />
                {t('course.curriculum')}
              </Button>
            </SheetTrigger>
            <SheetContent
              closeLabel={t('common.close')}
              aria-describedby={undefined}
              className="overflow-y-auto"
            >
              <SheetHeader>
                <SheetTitle>{t('course.curriculum')}</SheetTitle>
              </SheetHeader>
              <div className="px-4 pb-6">
                <CourseProgress course={course} />
                <CurriculumNav course={course} lessonId={lessonId} onNavigate={() => setDrawerOpen(false)} />
              </div>
            </SheetContent>
          </Sheet>
        </div>
        <div className="mx-auto max-w-[75ch]">
          <div className="xl:hidden">
            <CourseProgress course={course} />
          </div>
          {children}
        </div>
      </article>
    </div>
  )
}
