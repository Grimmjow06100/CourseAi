import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { ComponentWorkbench } from '@/app/component-workbench'
import './index.css'

const root = document.getElementById('root')
if (!root) throw new Error('Missing React root')

createRoot(root).render(
  <StrictMode>
    <ComponentWorkbench />
  </StrictMode>,
)
