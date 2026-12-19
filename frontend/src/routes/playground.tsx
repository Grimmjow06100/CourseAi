import { useLocation } from '@tanstack/react-router'
import { AuthConfigurationError, CognitoSession } from '@/features/authentication/components/cognito-session'
import { readApplicationMode } from '@/features/authentication/model/auth-config'
import { ComponentWorkbench } from '@/playgrounds/component-workbench'

export function PlaygroundRoute() {
  const location = useLocation()
  const mode = readApplicationMode(import.meta.env, window.location.origin)
  const standaloneMock =
    location.pathname === '/playground' && new URLSearchParams(location.searchStr).get('source') === 'mock'

  if (standaloneMock || mode.kind === 'workbench') {
    return <ComponentWorkbench apiLoginHref={mode.kind === 'authenticated' ? '/playground' : undefined} />
  }
  if (mode.kind === 'configuration-error') return <AuthConfigurationError />

  return (
    <CognitoSession config={mode.config} mockHref="/playground?source=mock">
      {(session) => <ComponentWorkbench session={session} />}
    </CognitoSession>
  )
}
