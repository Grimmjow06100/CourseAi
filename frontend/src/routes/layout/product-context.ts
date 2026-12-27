import { createContext, use } from 'react'
import type { CourseTransport } from '@/features/course-reader/api/course-api'
import type { GenerationTransport } from '@/features/generation/api/generation-api'
import type { QuizTransport } from '@/features/quiz/api/quiz-api'

export interface Product {
  signOut: () => void
  courses: CourseTransport
  quizzes: QuizTransport
  generations: GenerationTransport
}

export const ProductContext = createContext<Product | null>(null)

export function useProduct() {
  const product = use(ProductContext)
  if (!product) throw new Error('This page must be rendered behind the session')
  return product
}
