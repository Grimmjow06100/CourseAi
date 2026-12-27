import { useEffect, useRef } from 'react'
import { useRouterState } from '@tanstack/react-router'

export const mainContentId = 'content'

/** Without a page load, a screen reader would stay on the link that was followed. */
export function usePageFocus() {
  const path = useRouterState({ select: ({ resolvedLocation }) => resolvedLocation?.pathname })
  const shownPath = useRef(path)

  useEffect(() => {
    if (shownPath.current === path) return
    const firstPage = shownPath.current === undefined
    shownPath.current = path
    if (!firstPage) document.getElementById(mainContentId)?.focus({ preventScroll: true })
  }, [path])
}
