import type { components } from '@/shared/api/schema.gen'

type Schemas = components['schemas']

export type Course = Schemas['CourseResponse']
export type Module = Schemas['ModuleResponse']
export type Lesson = Schemas['LessonResponse']
export type QuizState = Schemas['QuizStateResponse']
export type MdxCatalog = Schemas['MdxCatalogResponse']

export function durationText(minutes: number) {
  if (minutes < 60) return `${minutes} min`
  const rest = minutes % 60
  return `${Math.floor(minutes / 60)} h${rest ? ` ${String(rest).padStart(2, '0')}` : ''}`
}

export type CourseTarget = { kind: 'lesson'; lessonId: string } | { kind: 'quiz'; quizId: string }

export interface NextStep {
  title: string
  target: CourseTarget
}

export function isGenerating(course: Course) {
  return course.status === 'lessons_generating' || course.status === 'content_generating'
}

/** Follows the reading order. The server decides what is completed, unlocked and passed. */
export function nextStep(course: Course): NextStep | undefined {
  for (const module of course.modules) {
    const lesson = module.lessons.find((candidate) => !candidate.completed && candidate.content !== null)
    if (lesson) return { title: lesson.title, target: { kind: 'lesson', lessonId: lesson.id } }
    if (module.quiz?.unlocked && !module.quiz.passed) {
      return {
        title: `Quiz du module : ${module.title}`,
        target: { kind: 'quiz', quizId: module.quiz.id },
      }
    }
  }
  if (course.quiz?.unlocked && !course.quiz.passed) {
    return { title: 'Quiz final', target: { kind: 'quiz', quizId: course.quiz.id } }
  }
  return undefined
}

export function findLesson(course: Course, lessonId: string) {
  const lessons = course.modules.flatMap((module) => module.lessons.map((lesson) => ({ module, lesson })))
  const index = lessons.findIndex(({ lesson }) => lesson.id === lessonId)
  const found = lessons[index]
  return found && { ...found, previous: lessons[index - 1]?.lesson, next: lessons[index + 1]?.lesson }
}

/** The lesson a quiz belongs to. The other quizzes cover a module or the whole course. */
export function lessonOfQuiz(course: Course, quizId: string) {
  return course.modules.flatMap((module) => module.lessons).find((lesson) => lesson.quizId === quizId)
}
