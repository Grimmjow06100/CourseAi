import path from 'node:path'

// Dependencies between product features are declared explicitly.
const featureDependencies = {
  authentication: [],
  generation: [],
  catalog: ['generation'],
  'course-reader': ['catalog', 'generation'],
  quiz: [],
  progress: [],
}

const featureLayers = {
  model: ['model'],
  api: ['model', 'api'],
  hooks: ['model', 'api', 'hooks'],
  components: ['model', 'hooks', 'components'],
}

const reactPackages = [
  'react',
  'react-dom',
  'react-oidc-context',
  '@tanstack/react-query',
  '@tanstack/react-router',
]

export default {
  meta: {
    type: 'problem',
    schema: [],
    messages: { boundary: '{{source}} must not depend on {{target}}.' },
  },
  create(context) {
    const filename = context.filename.replaceAll('\\', '/')
    const rootIndex = filename.lastIndexOf('/src/')
    if (rootIndex < 0) return {}
    const root = filename.slice(0, rootIndex + 5)
    const source = filename.slice(root.length)

    function check(node) {
      const specifier = node.source?.value
      if (typeof specifier !== 'string') return
      const target = specifier.startsWith('@/')
        ? specifier.slice(2)
        : specifier.startsWith('.')
          ? path.posix.relative(
              root,
              path.posix.normalize(path.posix.join(path.posix.dirname(filename), specifier)),
            )
          : null
      const [layer, feature, featureLayer] = source.split('/')
      if (target === null) {
        if (
          layer === 'features' &&
          ['model', 'api'].includes(featureLayer) &&
          reactPackages.some((name) => specifier === name || specifier.startsWith(`${name}/`))
        )
          context.report({ node, messageId: 'boundary', data: { source, target: specifier } })
        return
      }

      const [targetLayer, targetFeature, targetFeatureLayer] = target.split('/')
      let forbidden = false
      if (layer === 'shared') {
        forbidden = ['app', 'routes', 'features', 'playgrounds', 'components'].includes(targetLayer)
      }
      if (layer === 'components' && feature === 'ui') {
        forbidden = ['app', 'routes', 'features', 'playgrounds'].includes(targetLayer)
      }
      if (layer === 'features') {
        forbidden =
          ['app', 'routes', 'playgrounds'].includes(targetLayer) ||
          (targetLayer === 'components' && featureLayer !== 'components')
        if (targetLayer === 'features') {
          forbidden =
            !featureLayers[featureLayer]?.includes(targetFeatureLayer) ||
            (targetFeature !== feature && !featureDependencies[feature]?.includes(targetFeature))
        }
      }
      if (layer === 'playgrounds') forbidden = ['app', 'routes'].includes(targetLayer)
      if (layer === 'routes') {
        forbidden =
          targetLayer === 'app' || (targetLayer === 'playgrounds' && source !== 'routes/playground.tsx')
      }
      if (layer === 'app') forbidden = targetLayer === 'playgrounds'
      if (target === 'routes/playground' || target === 'routes/playground.tsx') {
        forbidden = source !== 'app/router.ts' || node.type !== 'ImportExpression'
      }
      if (forbidden) context.report({ node, messageId: 'boundary', data: { source, target } })
    }

    return {
      ImportDeclaration: check,
      ExportNamedDeclaration: check,
      ExportAllDeclaration: check,
      ImportExpression: check,
    }
  },
}
