import type { MdxCatalog } from '@/features/course-reader/model/course'

/** Catalogue and lessons of the corpus that also tests the Go validator. */
const catalogs = import.meta.glob<MdxCatalog>(
  '../../../../backend/workers/internal/domain/course/testdata/mdx/catalog.v1.json',
  { eager: true, import: 'default' },
)
const lessons = import.meta.glob<string>(
  '../../../../backend/workers/internal/domain/course/testdata/mdx/valid/*.mdx',
  { eager: true, import: 'default', query: '?raw' },
)

export function corpusCatalog() {
  const [catalog] = Object.values(catalogs)
  if (!catalog) throw new Error('Le catalogue MDX du corpus est introuvable.')
  return catalog
}

export function corpusLesson(name: string) {
  const content = Object.entries(lessons).find(([path]) => path.endsWith(`/${name}.mdx`))?.[1]
  if (!content) throw new Error(`La leçon ${name} du corpus est introuvable.`)
  return content
}
