import { useTranslation } from 'react-i18next'
import { Progress } from '@/components/ui/progress'
import type { Course } from '@/shared/api/types'

export function CourseProgress({ course }: { course: Course }) {
  const { t } = useTranslation()
  const lessons = course.modules.flatMap((module) => module.lessons)
  const completed = lessons.filter((lesson) => lesson.completed).length
  return (
    <div className="mb-6 space-y-2">
      <div className="flex items-center justify-between gap-3 text-sm font-medium">
        <span>{t('learning.progress')}</span>
        <span>{course.progressPercent}%</span>
      </div>
      <Progress value={course.progressPercent} aria-label={t('learning.progress')} />
      <p className="text-xs text-muted-foreground">
        {t('learning.completedCount', { completed, total: lessons.length })}
      </p>
    </div>
  )
}
