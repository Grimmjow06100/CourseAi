import { defineConfig, loadEnv } from 'vite'
import react, { reactCompilerPreset } from '@vitejs/plugin-react'
import babel from '@rolldown/plugin-babel'
import tailwindcss from '@tailwindcss/vite'
import { readFileSync } from 'node:fs'
import { fileURLToPath, URL } from 'node:url'

export default defineConfig(({ command, isPreview, mode }) => {
  const env = loadEnv(mode, process.cwd(), ['VITE_COGNITO_REDIRECT_URI', 'COURSE_AI_DEV_API_URL'])
  const callback = env.VITE_COGNITO_REDIRECT_URI ?? ''
  const localHttps = /^https:\/\/(?:localhost|127\.0\.0\.1|\[::1\])(?=[:/])/.test(callback)
  const apiTarget = env.COURSE_AI_DEV_API_URL?.trim()
  const proxyTarget = apiTarget === '' ? undefined : apiTarget

  return {
    plugins: [react(), babel({ presets: [reactCompilerPreset()] }), tailwindcss()],
    define: {
      __PLAYGROUND_DEV_SERVER__: JSON.stringify(command === 'serve' && !isPreview),
    },
    resolve: {
      alias: {
        '@': fileURLToPath(new URL('./src', import.meta.url)),
      },
    },
    server: {
      // The local reader shows the lessons of the corpus shared with the worker tests.
      fs: { allow: ['.', '../backend/workers/internal/domain/course/testdata/mdx'] },
      proxy: { '/api': proxyTarget ?? 'http://127.0.0.1:8080' },
      ...(command === 'serve' && !isPreview && localHttps ? { https: localCertificate() } : {}),
    },
  }
})

function localCertificate() {
  try {
    return {
      cert: readFileSync(new URL('../.local/cognito/localhost.pem', import.meta.url)),
      key: readFileSync(new URL('../.local/cognito/localhost-key.pem', import.meta.url)),
    }
  } catch (error) {
    throw new Error('Certificat HTTPS local manquant. Voir frontend/README.md, Connexion Cognito.', {
      cause: error,
    })
  }
}
