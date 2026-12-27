import { findLesson, lessonOfQuiz, nextStep } from './course'
import type { Course, Lesson, Module, QuizState } from './course'

const at = '2026-12-26T09:00:00Z'

function lesson(id: string, state: Partial<Lesson> = {}): Lesson {
  return {
    id,
    moduleId: 'm',
    order: 1,
    title: id,
    learningGoal: '',
    estimatedMinutes: 10,
    technicalKeywords: [],
    content: 'Texte',
    componentsVersion: 1,
    keyTakeaways: [],
    quizId: `quiz-${id}`,
    completed: false,
    createdAt: at,
    updatedAt: at,
    ...state,
  }
}

function module(id: string, lessons: Lesson[], quiz: QuizState | null): Module {
  return {
    id,
    courseId: 'c',
    order: 1,
    title: id,
    description: '',
    keyLearningPoints: [],
    estimatedMinutes: 10,
    lessons,
    quiz,
    completed: Boolean(quiz?.passed),
    createdAt: at,
    updatedAt: at,
  }
}

function course(modules: Module[], quiz: QuizState | null = null): Course {
  return {
    id: 'c',
    requestId: 'r',
    language: 'fr',
    status: 'completed',
    initialUserPrompt: '',
    title: 'Formation',
    synopsis: '',
    targetAudience: null,
    currentLevel: 'beginner',
    targetLevel: 'intermediate',
    prerequisites: [],
    goals: [],
    acquiredSkills: [],
    estimatedMinutes: 10,
    progressPercent: 0,
    modules,
    quiz,
    completed: Boolean(quiz?.passed),
    createdAt: at,
    updatedAt: at,
  }
}

const done = { completed: true }
const passed = (id: string) => ({ id, unlocked: true, passed: true })
const open = (id: string) => ({ id, unlocked: true, passed: false })
const locked = (id: string) => ({ id, unlocked: false, passed: false })

test('continues with the first readable lesson, then the module quiz, then the final quiz', () => {
  const first = module('m1', [lesson('a', done), lesson('b')], locked('q1'))
  const second = module('m2', [lesson('c')], locked('q2'))
  expect(nextStep(course([first, second], locked('final')))?.target).toEqual({
    kind: 'lesson',
    lessonId: 'b',
  })

  const read = module('m1', [lesson('a', done), lesson('b', done)], open('q1'))
  expect(nextStep(course([read, second], locked('final')))?.target).toEqual({ kind: 'quiz', quizId: 'q1' })

  const finished = module('m1', [lesson('a', done)], passed('q1'))
  expect(nextStep(course([finished], open('final')))?.target).toEqual({ kind: 'quiz', quizId: 'final' })
  expect(nextStep(course([finished], passed('final')))).toBeUndefined()
})

test('skips a lesson that is not written yet', () => {
  const waiting = module('m1', [lesson('a', { content: null }), lesson('b')], locked('q1'))
  expect(nextStep(course([waiting]))?.target).toEqual({ kind: 'lesson', lessonId: 'b' })
  expect(nextStep(course([module('m1', [lesson('a', { content: null })], null)]))).toBeUndefined()
})

test('finds the neighbours of a lesson across modules and the lesson of a quiz', () => {
  const value = course([module('m1', [lesson('a'), lesson('b')], null), module('m2', [lesson('c')], null)])
  const found = findLesson(value, 'b')
  expect([found?.previous?.id, found?.module.id, found?.next?.id]).toEqual(['a', 'm1', 'c'])
  expect(findLesson(value, 'unknown')).toBeUndefined()
  expect(lessonOfQuiz(value, 'quiz-c')?.id).toBe('c')
  expect(lessonOfQuiz(value, 'final')).toBeUndefined()
})
