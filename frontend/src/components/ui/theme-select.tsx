import { useState } from 'react'
import { Monitor, Moon, Sun } from 'lucide-react'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { readThemePreference, selectTheme } from '@/shared/lib/theme-preference'

const themeIcons = { system: Monitor, light: Sun, dark: Moon }

export function ThemeSelect() {
  const [preference, setPreference] = useState(readThemePreference)
  const Icon = themeIcons[preference]

  return (
    <div className="relative flex-none">
      <Icon
        aria-hidden="true"
        className="text-muted-foreground pointer-events-none absolute start-2.5 top-1/2 z-10 size-4 -translate-y-1/2"
      />
      <NativeSelect
        aria-label="Thème de l’application"
        className="min-w-28 cursor-pointer ps-8 pe-8"
        size="sm"
        value={preference}
        onChange={(event) => setPreference(selectTheme(event.currentTarget.value))}
      >
        <NativeSelectOption value="system">Système</NativeSelectOption>
        <NativeSelectOption value="light">Clair</NativeSelectOption>
        <NativeSelectOption value="dark">Sombre</NativeSelectOption>
      </NativeSelect>
    </div>
  )
}
