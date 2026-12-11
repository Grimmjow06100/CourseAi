import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { ComponentWorkbench } from '@/app/component-workbench'
import { readApplicationMode } from '@/features/authentication/auth-config'
import { AuthConfigurationError, CognitoSession } from '@/features/authentication/cognito-session'
import { initializeTheme } from '@/shared/lib/theme-preference'
import './index.css'

const root = document.getElementById('root')
if (!root) throw new Error('Missing React root')

const stopFollowingSystemTheme = initializeTheme()
import.meta.hot?.dispose(stopFollowingSystemTheme)

const mode = readApplicationMode(import.meta.env, window.location.origin)
const location = new URL(window.location.href)
const standaloneMock =
  import.meta.env.DEV && location.pathname === '/' && location.searchParams.get('source') === 'mock'

function renderApplication() {
  if (standaloneMock || mode.kind === 'workbench') {
    return <ComponentWorkbench apiLoginHref={mode.kind === 'authenticated' ? '/' : undefined} />
  }
  if (mode.kind === 'configuration-error') return <AuthConfigurationError />
  return (
    <CognitoSession config={mode.config} mockHref={import.meta.env.DEV ? '/?source=mock' : undefined}>
      {(session) => <ComponentWorkbench session={session} />}
    </CognitoSession>
  )
}

createRoot(root).render(<StrictMode>{renderApplication()}</StrictMode>)
