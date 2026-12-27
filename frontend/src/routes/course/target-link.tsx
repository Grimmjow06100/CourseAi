import type { ComponentProps } from 'react'
import { Link } from '@tanstack/react-router'
import type { CourseTarget } from '@/features/course-reader/model/course'

export function TargetLink({
  courseId,
  target,
  ...props
}: { courseId: string; target: CourseTarget } & Pick<
  ComponentProps<'a'>,
  'className' | 'children' | 'aria-current'
>) {
  return target.kind === 'lesson' ? (
    <Link
      to="/courses/$courseId/lessons/$lessonId"
      params={{ courseId, lessonId: target.lessonId }}
      {...props}
    />
  ) : (
    <Link to="/courses/$courseId/quizzes/$quizId" params={{ courseId, quizId: target.quizId }} {...props} />
  )
}
