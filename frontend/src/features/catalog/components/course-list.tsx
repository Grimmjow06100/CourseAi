import type { ComponentType } from 'react'
import { Badge } from '@/components/ui/badge'
import { Progress } from '@/components/ui/progress'
import { DeleteButton } from '@/features/generation/components/delete-button'
import type { CourseLinkProps } from '@/features/generation/components/tracking-view'
import { languageLabels, levelRange } from '@/features/generation/model/labels'
import { courseLabel, progressText } from '../model/course-list'
import type { CourseSummary } from '../model/course-list'

const dateFormat = new Intl.DateTimeFormat('fr', { day: 'numeric', month: 'short', year: 'numeric' })

export function CourseList({
  courses,
  CourseLink,
  remove,
}: {
  courses: CourseSummary[]
  CourseLink: ComponentType<CourseLinkProps>
  remove: (courseId: string) => Promise<void>
}) {
  return (
    <ul className="divide-y border-y">
      {courses.map((course) => {
        const label = courseLabel(course)
        const details = [
          levelRange(course.currentLevel, course.targetLevel),
          languageLabels[course.language],
          `créée le ${dateFormat.format(new Date(course.createdAt))}`,
        ]
        return (
          <li key={course.id} className="flex flex-wrap items-center gap-x-6 gap-y-3 py-5">
            <div className="grid min-w-0 flex-[4_1_21rem] gap-1.5">
              <div className="flex flex-wrap items-center gap-2">
                <h3 className="font-semibold">
                  <CourseLink courseId={course.id} className="underline-offset-4 hover:underline">
                    {course.title}
                  </CourseLink>
                </h3>
                {label && (
                  <Badge variant="outline" className="text-warning">
                    {label}
                  </Badge>
                )}
              </div>
              <p className="text-sm leading-relaxed text-muted-foreground">{course.synopsis}</p>
              <p className="text-[0.8125rem] text-muted-foreground">{details.filter(Boolean).join(' · ')}</p>
            </div>
            <div className="grid min-w-32 flex-[1_1_9rem] gap-1.5 sm:max-w-64">
              <span
                className={`text-[0.8125rem] ${course.progressPercent >= 100 ? 'text-success' : 'text-muted-foreground'}`}
              >
                {progressText(course.progressPercent)}
              </span>
              <Progress aria-label={`Progression de ${course.title}`} value={course.progressPercent} />
            </div>
            <DeleteButton
              name={course.title}
              description="La demande, toutes les leçons, les quiz et ta progression seront supprimés. Tu ne pourras pas revenir en arrière."
              action="Supprimer la formation"
              remove={() => remove(course.id)}
            />
          </li>
        )
      })}
    </ul>
  )
}
