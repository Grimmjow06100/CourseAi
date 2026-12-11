export type ThemePreference = 'system' | 'light' | 'dark'

const storageKey = 'course-ai.theme'
const darkScheme = '(prefers-color-scheme: dark)'

function parsePreference(value: string | null | undefined): ThemePreference {
  return value === 'light' || value === 'dark' ? value : 'system'
}

export function readThemePreference() {
  return parsePreference(document.documentElement.dataset.theme)
}

function applyTheme(preference: ThemePreference, systemIsDark: boolean) {
  const root = document.documentElement
  root.dataset.theme = preference
  root.classList.toggle('dark', preference === 'dark' || (preference === 'system' && systemIsDark))
}

export function initializeTheme() {
  const system = window.matchMedia(darkScheme)
  let saved: string | null = null
  try {
    saved = window.localStorage.getItem(storageKey)
  } catch {
    // The system preference remains available when storage is disabled.
  }
  applyTheme(parsePreference(saved), system.matches)

  function followSystem(event: MediaQueryListEvent) {
    if (readThemePreference() === 'system') applyTheme('system', event.matches)
  }

  system.addEventListener('change', followSystem)
  return () => system.removeEventListener('change', followSystem)
}

export function selectTheme(value: string) {
  const preference = parsePreference(value)
  applyTheme(preference, window.matchMedia(darkScheme).matches)
  try {
    window.localStorage.setItem(storageKey, preference)
  } catch {
    // The choice is applied for the current page even without storage.
  }
  return preference
}
