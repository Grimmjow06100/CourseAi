import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { RouterProvider } from '@tanstack/react-router'
import { router } from '@/app/router'
import { initializeTheme } from '@/shared/lib/theme-preference'
import './index.css'

const root = document.getElementById('root')
if (!root) throw new Error('Missing React root')

const stopFollowingSystemTheme = initializeTheme()
import.meta.hot?.dispose(stopFollowingSystemTheme)

createRoot(root).render(
  <StrictMode>
    <RouterProvider router={router} />
  </StrictMode>,
)
