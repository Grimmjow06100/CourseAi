import { Link } from '@tanstack/react-router'
import type { CourseLinkProps } from '@/features/generation/components/tracking-view'

export function CourseLink({ courseId, lessonId, ...props }: CourseLinkProps) {
  return lessonId ? (
    <Link to="/courses/$courseId/lessons/$lessonId" params={{ courseId, lessonId }} {...props} />
  ) : (
    <Link to="/courses/$courseId" params={{ courseId }} {...props} />
  )
}
