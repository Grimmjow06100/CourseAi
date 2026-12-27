const sessionPaths = ['/callback', '/logout']

/** Kept in the OIDC state, so that signing in comes back to the page that asked for it. */
export function returnState(location: Pick<Location, 'pathname' | 'search' | 'hash'>) {
  if (sessionPaths.includes(location.pathname)) return undefined
  return { returnTo: `${location.pathname}${location.search}${location.hash}` }
}

/** Only a path of this application is followed. */
export function returnPath(state: unknown, origin: string) {
  if (typeof state !== 'object' || state === null || !('returnTo' in state)) return undefined
  const { returnTo } = state
  if (typeof returnTo !== 'string' || !returnTo.startsWith('/')) return undefined
  const url = URL.canParse(returnTo, origin) ? new URL(returnTo, origin) : undefined
  return url?.origin === origin ? `${url.pathname}${url.search}${url.hash}` : undefined
}
