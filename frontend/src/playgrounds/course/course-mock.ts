import type { CourseTransport } from '@/features/course-reader/api/course-api'
import type { Course, Lesson, Module } from '@/features/course-reader/model/course'
import type { QuizTransport } from '@/features/quiz/api/quiz-api'
import type { Quiz, QuizAnswer, QuizAttempt, QuizQuestion } from '@/features/quiz/model/quiz'
import { ApiRequestError } from '@/shared/api/api-client'
import { wait } from '../wait'
import { corpusCatalog, corpusLesson } from './mdx-corpus'

export const mockCourseId = 'mock-course'

const passingScorePercent = 80
const createdAt = '2026-12-26T09:00:00Z'

interface MockQuestion {
  type: QuizQuestion['type']
  question: string
  right: string[]
  wrong: string[]
  explanation: string
}

interface MockLesson {
  id: string
  title: string
  goal: string
  minutes: number
  keywords: string[]
  takeaways: string[]
  questions: MockQuestion[]
}

export const mockModules: { id: string; title: string; description: string; lessons: MockLesson[] }[] = [
  {
    id: 'module-1',
    title: 'Prendre en main les bases',
    description: 'Lire et corriger ce qui bloque un service.',
    lessons: [
      {
        id: 'linux-permissions',
        title: 'Comprendre les droits Linux',
        goal: 'Lire puis corriger les droits d’un fichier.',
        minutes: 15,
        keywords: ['chmod', 'ls -l'],
        takeaways: [
          'Les droits se lisent en trois blocs : propriétaire, groupe, autres.',
          'Un script a besoin du droit x pour se lancer.',
          'chmod 777 donne tous les droits à tout le monde.',
        ],
        questions: [
          {
            type: 'single_choice',
            question: 'Quelle commande ajoute le droit d’exécution au propriétaire ?',
            right: ['chmod u+x deploy.sh'],
            wrong: ['chown u+x deploy.sh', 'ls -l deploy.sh'],
            explanation: 'chmod modifie les droits, et u+x vise le propriétaire.',
          },
          {
            type: 'true_false',
            question: 'chmod 777 est un bon réglage par défaut.',
            right: ['Faux'],
            wrong: ['Vrai'],
            explanation: 'Tout le monde pourrait alors modifier le fichier.',
          },
          {
            type: 'multiple_choice',
            question: 'Que permet le bloc r-x ?',
            right: ['Lire', 'Exécuter'],
            wrong: ['Écrire'],
            explanation: 'Le tiret à la place du w retire l’écriture.',
          },
        ],
      },
      {
        id: 'sql-index',
        title: 'Créer un index utile',
        goal: 'Décider quand un index vaut son coût.',
        minutes: 20,
        keywords: ['PostgreSQL', 'EXPLAIN'],
        takeaways: [
          'Un index accélère certaines lectures et ralentit les écritures.',
          'EXPLAIN ANALYZE montre le plan réellement exécuté.',
          'Un parcours complet est normal sur une petite table.',
        ],
        questions: [
          {
            type: 'true_false',
            question: 'Un index ralentit les écritures.',
            right: ['Vrai'],
            wrong: ['Faux'],
            explanation: 'PostgreSQL met l’index à jour à chaque écriture.',
          },
          {
            type: 'single_choice',
            question: 'Que signifie Seq Scan dans un plan ?',
            right: ['Toute la table est lue'],
            wrong: ['L’index est lu', 'La requête a échoué'],
            explanation: 'Seq Scan désigne un parcours séquentiel de la table.',
          },
          {
            type: 'single_choice',
            question: 'Que faire avant de créer un index ?',
            right: ['Mesurer la requête'],
            wrong: ['Supprimer la table', 'Doubler la mémoire'],
            explanation: 'Le plan mesuré dit si l’index apporterait quelque chose.',
          },
        ],
      },
    ],
  },
  {
    id: 'module-2',
    title: 'Passer en production',
    description: 'Rendre un service observable et robuste.',
    lessons: [
      {
        id: 'go-errors',
        title: 'Gérer les erreurs en Go',
        goal: 'Ajouter du contexte sans perdre l’erreur d’origine.',
        minutes: 25,
        keywords: ['Go', 'errors.Is'],
        takeaways: [
          'En Go, une erreur est une valeur renvoyée par la fonction.',
          'Le verbe %w garde l’erreur d’origine.',
          'Une erreur se journalise une seule fois.',
        ],
        questions: [
          {
            type: 'single_choice',
            question: 'Quel verbe de fmt.Errorf enveloppe une erreur ?',
            right: ['%w'],
            wrong: ['%d', '%q'],
            explanation: '%w conserve l’erreur pour errors.Is et errors.As.',
          },
          {
            type: 'true_false',
            question: 'Il faut journaliser une erreur à chaque niveau.',
            right: ['Faux'],
            wrong: ['Vrai'],
            explanation: 'Une seule ligne suffit, là où l’erreur est traitée.',
          },
          {
            type: 'single_choice',
            question: 'Comment tester une erreur enveloppée ?',
            right: ['errors.Is'],
            wrong: ['strings.Split', 'panic'],
            explanation: 'errors.Is parcourt toute la chaîne des erreurs.',
          },
        ],
      },
      {
        id: 'kubernetes-probes',
        title: 'Configurer les sondes Kubernetes',
        goal: 'Distinguer un conteneur vivant d’un conteneur prêt.',
        minutes: 30,
        keywords: ['Kubernetes', 'readiness'],
        takeaways: [
          'La sonde readiness retire un pod du Service.',
          'La sonde liveness redémarre le conteneur.',
          'Une sonde de vie ne doit pas dépendre de la base.',
        ],
        questions: [
          {
            type: 'single_choice',
            question: 'Quelle sonde redémarre un conteneur ?',
            right: ['liveness'],
            wrong: ['readiness', 'service'],
            explanation: 'Un échec de liveness fait redémarrer le conteneur.',
          },
          {
            type: 'true_false',
            question: 'La sonde de vie doit tester la base de données.',
            right: ['Faux'],
            wrong: ['Vrai'],
            explanation: 'Une panne de la base redémarrerait tous les pods.',
          },
          {
            type: 'single_choice',
            question: 'Que fait un échec de readiness ?',
            right: ['Le pod ne reçoit plus de trafic'],
            wrong: ['Le pod est supprimé', 'Le nœud redémarre'],
            explanation: 'Le pod reste en vie mais sort du Service.',
          },
        ],
      },
    ],
  },
]

interface GradedQuestion {
  view: QuizQuestion
  correctOptionIds: string[]
  explanation: string
  lesson: MockLesson
}

const lessonQuizId = (lesson: MockLesson) => `quiz-${lesson.id}`
const moduleQuizId = (moduleId: string) => `quiz-${moduleId}`
const courseQuizId = 'quiz-course'

/** Plays the server: it alone knows the answers, the locks and the progress. */
export function createMockCourseTransport(): CourseTransport & QuizTransport {
  const passed = new Set<string>()
  const lessonDone = (lesson: MockLesson) => passed.has(lessonQuizId(lesson))
  const moduleUnlocked = (module: (typeof mockModules)[number]) => module.lessons.every(lessonDone)
  const courseUnlocked = () => mockModules.every((module) => passed.has(moduleQuizId(module.id)))

  function definition(quizId: string) {
    for (const module of mockModules) {
      if (quizId === moduleQuizId(module.id)) {
        return {
          scope: 'module' as const,
          title: `Quiz du module : ${module.title}`,
          objective: module.description,
          lessons: module.lessons,
          unlocked: moduleUnlocked(module),
        }
      }
      const lesson = module.lessons.find((candidate) => quizId === lessonQuizId(candidate))
      if (lesson) {
        return {
          scope: 'lesson' as const,
          title: `Quiz : ${lesson.title}`,
          objective: lesson.goal,
          lessons: [lesson],
          unlocked: true,
        }
      }
    }
    if (quizId !== courseQuizId) throw new ApiRequestError('Ce quiz de test n’existe pas.', 404)
    return {
      scope: 'course' as const,
      title: 'Quiz final',
      objective: 'Vérifier tous les objectifs de la formation.',
      lessons: mockModules.flatMap((module) => module.lessons),
      unlocked: courseUnlocked(),
    }
  }

  function openQuiz(quizId: string) {
    const quiz = definition(quizId)
    if (!quiz.unlocked) throw new ApiRequestError('Ce quiz est verrouillé.', 409)
    return quiz
  }

  function courseView(): Course {
    const quizCount = mockModules.length + mockModules.flatMap((module) => module.lessons).length + 1
    return {
      id: mockCourseId,
      requestId: 'mock-request',
      language: 'fr',
      status: 'completed',
      initialUserPrompt: 'Je veux administrer un service en production.',
      title: 'Administrer un service en production',
      synopsis: 'Des droits Linux aux sondes Kubernetes.',
      targetAudience: null,
      currentLevel: 'beginner',
      targetLevel: 'intermediate',
      prerequisites: ['Savoir utiliser un terminal'],
      goals: ['Diagnostiquer un service'],
      acquiredSkills: ['Lire un plan SQL'],
      estimatedMinutes: sum(mockModules.flatMap((module) => module.lessons)),
      progressPercent: Math.floor((passed.size * 100) / quizCount),
      modules: mockModules.map(moduleView),
      quiz: { id: courseQuizId, unlocked: courseUnlocked(), passed: passed.has(courseQuizId) },
      completed: passed.has(courseQuizId),
      createdAt,
      updatedAt: createdAt,
    }
  }

  function moduleView(module: (typeof mockModules)[number], index: number): Module {
    const quizId = moduleQuizId(module.id)
    return {
      id: module.id,
      courseId: mockCourseId,
      order: index + 1,
      title: module.title,
      description: module.description,
      keyLearningPoints: [],
      estimatedMinutes: sum(module.lessons),
      lessons: module.lessons.map((lesson, order) => lessonView(module.id, lesson, order + 1)),
      quiz: { id: quizId, unlocked: moduleUnlocked(module), passed: passed.has(quizId) },
      completed: passed.has(quizId),
      createdAt,
      updatedAt: createdAt,
    }
  }

  function lessonView(moduleId: string, lesson: MockLesson, order: number): Lesson {
    return {
      id: lesson.id,
      moduleId,
      order,
      title: lesson.title,
      learningGoal: lesson.goal,
      estimatedMinutes: lesson.minutes,
      technicalKeywords: lesson.keywords,
      content: corpusLesson(lesson.id),
      componentsVersion: 1,
      keyTakeaways: lesson.takeaways,
      quizId: lessonQuizId(lesson),
      completed: lessonDone(lesson),
      createdAt,
      updatedAt: createdAt,
    }
  }

  return {
    async course(courseId, signal) {
      await wait(120, signal)
      if (courseId !== mockCourseId) throw new ApiRequestError('Cette formation de test n’existe pas.', 404)
      return courseView()
    },
    recordMarkdownFallback: () => Promise.resolve(),
    async catalog(_version, signal) {
      await wait(40, signal)
      return corpusCatalog()
    },
    async quiz(quizId, signal): Promise<Quiz> {
      await wait(120, signal)
      const quiz = openQuiz(quizId)
      return {
        id: quizId,
        courseId: mockCourseId,
        moduleId: null,
        lessonId: quiz.scope === 'lesson' ? (quiz.lessons[0]?.id ?? null) : null,
        scope: quiz.scope,
        title: quiz.title,
        objective: quiz.objective,
        passingScorePercent,
        passed: passed.has(quizId),
        questions: gradedQuestions(quiz.lessons).map(({ view }) => ({
          ...view,
          options: view.type === 'true_false' ? view.options : shuffled(view.options),
        })),
      }
    },
    async attempt(quizId, answers, signal) {
      await wait(240, signal)
      const quiz = openQuiz(quizId)
      const result = grade(quizId, gradedQuestions(quiz.lessons), answers, quiz.scope !== 'lesson')
      if (result.passed) passed.add(quizId)
      return result
    },
  }
}

function gradedQuestions(lessons: MockLesson[]): GradedQuestion[] {
  return lessons
    .flatMap((lesson) => lesson.questions.map((question) => ({ lesson, question })))
    .map(({ lesson, question }, index) => {
      const texts = question.type === 'true_false' ? ['Vrai', 'Faux'] : [...question.right, ...question.wrong]
      const options = texts.map((text, option) => ({ id: `option-${option + 1}`, text }))
      return {
        view: { order: index + 1, type: question.type, question: question.question, options },
        correctOptionIds: options
          .filter((option) => question.right.includes(option.text))
          .map((option) => option.id),
        explanation: question.explanation,
        lesson,
      }
    })
}

function grade(
  quizId: string,
  questions: GradedQuestion[],
  answers: QuizAnswer[],
  review: boolean,
): QuizAttempt {
  const results = questions.map(({ view, correctOptionIds, explanation, lesson }) => {
    const selectedOptionIds =
      answers.find((answer) => answer.questionOrder === view.order)?.selectedOptionIds ?? []
    return {
      order: view.order,
      correct:
        selectedOptionIds.length === correctOptionIds.length &&
        selectedOptionIds.every((id) => correctOptionIds.includes(id)),
      selectedOptionIds,
      correctOptionIds,
      explanation,
      lessonToReview: review ? { id: lesson.id, title: lesson.title } : null,
    }
  })
  const correctCount = results.filter((result) => result.correct).length
  const scorePercent = Math.floor((correctCount * 100) / results.length)
  return {
    id: crypto.randomUUID(),
    quizId,
    scorePercent,
    passingScorePercent,
    passed: scorePercent >= passingScorePercent,
    correctCount,
    questions: results,
    createdAt: new Date().toISOString(),
  }
}

function sum(lessons: MockLesson[]) {
  return lessons.reduce((total, lesson) => total + lesson.minutes, 0)
}

function shuffled<Item>(items: Item[]) {
  return items
    .map((item) => ({ item, rank: Math.random() }))
    .toSorted((first, second) => first.rank - second.rank)
    .map(({ item }) => item)
}
