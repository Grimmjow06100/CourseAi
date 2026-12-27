import { useEffect, useRef } from 'react'
import { Search } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import type { CourseView } from '../model/course-list'

const typingPause = 300

/** Every change goes back to the first page. */
export function CourseFilters({ view, change }: { view: CourseView; change: (view: CourseView) => void }) {
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined)
  const field = useRef<HTMLInputElement>(null)
  const { search = '', status, sort } = view

  useEffect(() => () => clearTimeout(timer.current), [])

  // The address can change without the field, with the back button for instance.
  useEffect(() => {
    if (field.current && field.current !== document.activeElement) field.current.value = search
  }, [search])

  function select(next: Pick<CourseView, 'status' | 'sort'>) {
    clearTimeout(timer.current)
    const typed = field.current?.value.trim() ?? ''
    change({ search: typed === '' ? undefined : typed, status, sort, ...next })
  }

  return (
    <search className="flex flex-wrap gap-2.5">
      <div className="relative flex-[1_1_16rem]">
        <Search
          className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
          aria-hidden="true"
        />
        <Input
          ref={field}
          type="search"
          className="h-11 pl-9"
          aria-label="Rechercher une formation"
          placeholder="Rechercher une formation"
          defaultValue={search}
          onChange={() => {
            clearTimeout(timer.current)
            timer.current = setTimeout(() => select({}), typingPause)
          }}
        />
      </div>
      <NativeSelect
        className="h-11"
        aria-label="Filtrer par état"
        value={status ?? ''}
        onChange={(event) => {
          const { value } = event.currentTarget
          select({ status: value === 'completed' || value === 'partial' ? value : undefined })
        }}
      >
        <NativeSelectOption value="">Tous les états</NativeSelectOption>
        <NativeSelectOption value="completed">Complètes</NativeSelectOption>
        <NativeSelectOption value="partial">Partielles</NativeSelectOption>
      </NativeSelect>
      <NativeSelect
        className="h-11"
        aria-label="Trier"
        value={sort ?? ''}
        onChange={(event) => {
          const { value } = event.currentTarget
          select({ sort: value === 'updated' || value === 'title' ? value : undefined })
        }}
      >
        <NativeSelectOption value="">Plus récentes</NativeSelectOption>
        <NativeSelectOption value="updated">Dernière modification</NativeSelectOption>
        <NativeSelectOption value="title">Titre</NativeSelectOption>
      </NativeSelect>
    </search>
  )
}
