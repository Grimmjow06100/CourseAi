import type { Page } from '@playwright/test'
import type { components } from '../../../src/shared/api/schema.gen'
import { app } from './session'

type Schemas = components['schemas']
type Course = Schemas['CourseResponse']

const at = '2026-12-26T09:00:00Z'
export const courseId = 'c0000000-0000-4000-8000-000000000001'
export const lessonIds = {
  probes: 'a0000000-0000-4000-8000-000000000001',
  rollout: 'a0000000-0000-4000-8000-000000000002',
}
export const quizIds = {
  probes: 'b0000000-0000-4000-8000-000000000001',
  rollout: 'b0000000-0000-4000-8000-000000000002',
  module: 'b0000000-0000-4000-8000-000000000003',
  final: 'b0000000-0000-4000-8000-000000000004',
}

function lesson(id: string, order: number, title: string, quizId: string): Schemas['LessonResponse'] {
  return {
    id,
    moduleId: 'd0000000-0000-4000-8000-000000000001',
    order,
    title,
    learningGoal: `Objectif : ${title}`,
    estimatedMinutes: 20,
    technicalKeywords: ['readiness'],
    content: '## Pourquoi\n\nUne sonde dit si le conteneur est prêt.',
    componentsVersion: 1,
    keyTakeaways: ['La sonde readiness coupe le trafic.'],
    quizId,
    completed: false,
    createdAt: at,
    updatedAt: at,
  }
}

export function courseFixture(): Course {
  return {
    id: courseId,
    requestId: 'e0000000-0000-4000-8000-000000000001',
    language: 'fr',
    status: 'completed',
    initialUserPrompt: 'Je veux déployer sur Kubernetes.',
    title: 'Kubernetes pour le développeur backend',
    synopsis: 'Déployer et diagnostiquer une application.',
    targetAudience: null,
    currentLevel: 'beginner',
    targetLevel: 'intermediate',
    prerequisites: ['Construire une image Docker'],
    goals: ['Déployer sans coupure'],
    acquiredSkills: [],
    estimatedMinutes: 40,
    progressPercent: 0,
    modules: [
      {
        id: 'd0000000-0000-4000-8000-000000000001',
        courseId,
        order: 1,
        title: 'Garder un service en vie',
        description: '',
        keyLearningPoints: [],
        estimatedMinutes: 40,
        lessons: [
          lesson(lessonIds.probes, 1, 'Configurer les sondes de santé', quizIds.probes),
          lesson(lessonIds.rollout, 2, 'Mettre à jour sans coupure', quizIds.rollout),
        ],
        quiz: { id: quizIds.module, unlocked: false, passed: false },
        completed: false,
        createdAt: at,
        updatedAt: at,
      },
    ],
    quiz: { id: quizIds.final, unlocked: false, passed: false },
    completed: false,
    createdAt: at,
    updatedAt: at,
  }
}

/** One course whose first lesson quiz has a single question. Passing it completes the lesson. */
export async function mockCourse(page: Page, course = courseFixture()) {
  await page.route(`${app}/api/courses/${course.id}`, (route) => route.fulfill({ json: course }))
  await page.route(`${app}/api/mdx-catalog/1`, (route) =>
    route.fulfill({ json: { version: 1, components: [] } }),
  )
  await page.route(`${app}/api/quizzes/${quizIds.probes}`, (route) =>
    route.fulfill({
      json: {
        id: quizIds.probes,
        courseId: course.id,
        moduleId: null,
        lessonId: lessonIds.probes,
        scope: 'lesson',
        title: 'Quiz : les sondes de santé',
        objective: 'Choisir la bonne sonde.',
        passingScorePercent: 80,
        passed: false,
        questions: [
          {
            order: 1,
            type: 'single_choice',
            question: 'Quelle sonde coupe le trafic ?',
            options: [
              { id: 'a', text: 'readiness' },
              { id: 'b', text: 'liveness' },
            ],
          },
        ],
      } satisfies Schemas['QuizResponse'],
    }),
  )
  await page.route(`${app}/api/quizzes/${quizIds.probes}/attempts`, async (route) => {
    const { answers } = route.request().postDataJSON() as Schemas['SubmitQuizAttemptRequest']
    const selected = answers[0]?.selectedOptionIds ?? []
    const passed = selected[0] === 'a'
    const first = course.modules[0]?.lessons[0]
    if (passed && first) {
      first.completed = true
      course.progressPercent = 25
    }
    await route.fulfill({
      json: {
        id: 'f0000000-0000-4000-8000-000000000001',
        quizId: quizIds.probes,
        scorePercent: passed ? 100 : 0,
        passingScorePercent: 80,
        passed,
        correctCount: passed ? 1 : 0,
        createdAt: at,
        questions: [
          {
            order: 1,
            correct: passed,
            selectedOptionIds: selected,
            correctOptionIds: ['a'],
            explanation: 'readiness retire le pod du Service.',
            lessonToReview: { id: lessonIds.probes, title: 'Configurer les sondes de santé' },
          },
        ],
      } satisfies Schemas['QuizAttemptResponse'],
    })
  })
  return course
}
