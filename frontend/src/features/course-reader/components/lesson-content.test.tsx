import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { MdxCatalog } from '../model/course'
import { mdxProblem } from '../model/mdx-guard'
import { LessonContent } from './lesson-content'
import { componentNames } from './mdx/registry'

// The corpus is shared with the Go validator: both sides must agree on what a lesson is.
const corpus = '../../../../../backend/workers/internal/domain/course/testdata/mdx'
const [catalog] = Object.values(
  import.meta.glob<MdxCatalog>(
    '../../../../../backend/workers/internal/domain/course/testdata/mdx/catalog.v1.json',
    { eager: true, import: 'default' },
  ),
) as [MdxCatalog]
const files = import.meta.glob<string>(
  '../../../../../backend/workers/internal/domain/course/testdata/mdx/*/*.mdx',
  { eager: true, import: 'default', query: '?raw' },
)
const documents = (folder: string) =>
  Object.entries(files)
    .filter(([path]) => path.startsWith(`${corpus}/${folder}/`))
    .map(([path, content]): [string, string] => [path.split('/').at(-1) ?? path, content])

function show(content: string) {
  return render(<LessonContent content={content} catalog={catalog} />).container
}

test('every catalogue component has a rendering', () => {
  expect(documents('valid')).toHaveLength(4)
  expect(documents('invalid').length).toBeGreaterThan(40)
  expect(componentNames.toSorted()).toEqual(catalog.components.map((component) => component.name).toSorted())
})

test.each(documents('valid'))('shows the valid lesson %s with its components', (_name, content) => {
  expect(mdxProblem(content, catalog)).toBeNull()
  const container = show(content)

  expect(within(container).getAllByRole('heading', { level: 2 }).length).toBeGreaterThan(1)
  expect(container.innerHTML).not.toMatch(/<cai-|&lt;[A-Z]/)
})

test.each(documents('invalid'))('never executes anything from %s', (_name, content) => {
  const container = show(content)

  expect(container.querySelector('script, img, iframe, style, object, embed')).toBeNull()
  for (const element of Array.from(container.querySelectorAll('*'))) {
    expect(element.getAttributeNames().filter((name) => name.startsWith('on'))).toEqual([])
    expect(element.getAttribute('href') ?? 'https:').toMatch(/^https:/)
  }
})

test.each(
  // "a < b" is refused by the worker, but MDX reads it as text and shows it safely.
  documents('invalid').filter(
    ([name]) =>
      /^(esm|expression|html_tag|unknown_component|unbalanced_tag)\./.test(name) &&
      name !== 'html_tag.comparison.mdx',
  ),
)('falls back to plain Markdown for %s and reports it', (_name, content) => {
  const onFallback = vi.fn()
  render(<LessonContent content={content} catalog={catalog} onFallback={onFallback} />)

  expect(onFallback).toHaveBeenCalledTimes(1)
  expect(screen.getByRole('heading', { name: 'Première partie' })).toBeVisible()
  expect(screen.getByText('Oui.')).toBeVisible()
})

test('drops the attributes and values outside the catalogue', () => {
  const container = show('<Callout type="info" onClick="alert(1)" title="Titre">\n\nTexte.\n\n</Callout>')

  expect(container.innerHTML).not.toContain('alert')
  expect(screen.getByRole('note', { name: 'Titre' })).toHaveTextContent('Texte.')
})

test('opens external links apart and keeps other addresses as text', () => {
  show('[doc](https://go.dev) [site](http://example.com) [clique](javascript:alert(1))')

  const links = screen.getAllByRole('link')
  expect(links).toHaveLength(1)
  expect(links[0]).toHaveAttribute('rel', 'noopener noreferrer nofollow')
  expect(links[0]).toHaveAttribute('target', '_blank')
  expect(screen.getByText('clique')).toBeVisible()
})

test('hides an answer until the learner asks for it', async () => {
  const user = userEvent.setup()
  show('<CheckPoint question="Pourquoi ?">\n\nParce que.\n\n</CheckPoint>')

  expect(screen.queryByText('Parce que.')).not.toBeInTheDocument()
  await user.click(screen.getByRole('button', { name: 'Voir la réponse' }))
  expect(screen.getByText('Parce que.')).toBeVisible()
})

test('switches tabs with the keyboard and turns the flashcards', async () => {
  const user = userEvent.setup()
  show(
    [
      '<Tabs>\n\n<Tab label="Linux">\n\napt\n\n</Tab>\n\n<Tab label="macOS">\n\nbrew\n\n</Tab>\n\n</Tabs>',
      '<Flashcards>\n\n<Flashcard front="Recto 1">\n\nVerso 1\n\n</Flashcard>\n\n<Flashcard front="Recto 2">\n\nVerso 2\n\n</Flashcard>\n\n</Flashcards>',
    ].join('\n\n'),
  )

  await user.click(screen.getByRole('tab', { name: 'Linux' }))
  await user.keyboard('{ArrowRight}')
  expect(screen.getByRole('tab', { name: 'macOS' })).toHaveAttribute('aria-selected', 'true')
  expect(screen.getByText('brew')).toBeVisible()

  await user.click(screen.getByRole('button', { name: 'Retourner la carte' }))
  expect(screen.getByText('Verso 1')).toBeVisible()
  await user.click(screen.getByRole('button', { name: 'Carte suivante' }))
  expect(screen.getByText('Recto 2')).toBeVisible()
  expect(screen.queryByText('Verso 2')).not.toBeInTheDocument()
})

test('shows a file tree with its folders and comments', () => {
  const container = show('<FileTree>\n\n- cmd/\n  - main.go — entrée\n- go.mod\n\n</FileTree>')

  expect(within(container).getAllByLabelText('Dossier')).toHaveLength(1)
  expect(within(container).getAllByLabelText('Fichier')).toHaveLength(2)
  expect(within(container).getByText('entrée')).toBeVisible()
})
