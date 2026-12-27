import { useEffect } from 'react'
import { useNavigate } from '@tanstack/react-router'

export function SessionReturnRoute() {
  const navigate = useNavigate()

  useEffect(() => {
    // The requested page may already be in the address bar while its code is still loading.
    if (!['/callback', '/logout'].includes(window.location.pathname)) return
    void navigate({ to: '/', replace: true })
  }, [navigate])

  return null
}
