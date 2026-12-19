import assert from 'node:assert/strict'
import test from 'node:test'
import { Linter } from 'eslint'
import architecture from './architecture.mjs'

function violations(filename, code) {
  return new Linter().verify(
    code,
    {
      files: ['**/*.{js,ts,tsx}'],
      plugins: { local: { rules: { architecture } } },
      rules: { 'local/architecture': 'error' },
    },
    { filename: `${process.cwd()}/src/${filename}` },
  )
}

test('shared cannot reach features through aliases, relative imports or re-exports', () => {
  for (const code of [
    "import x from '@/features/catalog/api'",
    "import x from '../../features/catalog/api'",
    "export * from '../../features/catalog/api'",
    "import('../../features/catalog/api')",
  ])
    assert.equal(violations('shared/api/example.js', code).length, 1, code)
})

test('features have a directed dependency graph, including relative imports', () => {
  assert.equal(
    violations('features/catalog/hooks/example.js', "import x from '../../generation/api/transport'").length,
    0,
  )
  assert.equal(
    violations('features/generation/hooks/example.js', "import x from '../../catalog/api/transport'").length,
    1,
  )
  assert.equal(violations('features/generation/hooks/example.js', "import x from '@/routes/index'").length, 1)
  assert.equal(
    violations('features/generation/hooks/example.js', "import x from '@/shared/api/query-keys'").length,
    0,
  )
})

test('features depend on their lower layers and keep React out of models and transport', () => {
  const allowed = [
    ['model', '@/features/generation/model/brief'],
    ['api', '../model/brief'],
    ['hooks', '../api/transport'],
    ['components', '../hooks/use-generation'],
    ['components', '@/components/ui/button'],
  ]
  const denied = [
    ['model', '../hooks/use-generation'],
    ['model', '../api/transport'],
    ['api', '../components/chat'],
    ['components', '../api/transport'],
    ['model', 'react'],
    ['api', '@tanstack/react-query'],
    ['hooks', '@/components/ui/button'],
  ]
  for (const [layer, target] of allowed)
    assert.equal(violations(`features/generation/${layer}/example.js`, `import x from '${target}'`).length, 0)
  for (const [layer, target] of denied)
    assert.equal(violations(`features/generation/${layer}/example.js`, `import x from '${target}'`).length, 1)
})

test('only the dedicated development route can compose playgrounds', () => {
  const target = "import x from '@/playgrounds/component-workbench'"
  for (const file of [
    'features/generation/components/example.js',
    'shared/lib/example.js',
    'components/ui/example.js',
    'app/example.js',
    'routes/home.js',
  ]) {
    assert.equal(violations(file, target).length, 1)
  }
  assert.equal(violations('routes/playground.tsx', target).length, 0)
  assert.equal(violations('app/router.ts', "import('@/routes/playground')").length, 0)
  assert.equal(violations('app/router.js', "import('@/routes/playground')").length, 1)
  assert.equal(violations('routes/home.js', "import x from '@/routes/playground'").length, 1)
  assert.equal(
    violations(
      'playgrounds/generation/example.js',
      "import x from '@/features/authentication/model/verified-session'",
    ).length,
    0,
  )
})

test('composition and UI primitives keep their respective responsibilities', () => {
  assert.equal(violations('routes/example.js', "import x from '@/features/catalog/api'").length, 0)
  assert.equal(violations('components/ui/example.js', "import x from '@/features/catalog/api'").length, 1)
})
