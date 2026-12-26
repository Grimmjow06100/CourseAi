import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { childComponents } from './mdx-props'
import type { MdxProps } from './mdx-props'

export function Variants({ children }: MdxProps) {
  const tabs = childComponents(children).map((tab, index) => ({
    value: String(index),
    label: tab.props.label ?? `Variante ${index + 1}`,
    content: tab,
  }))
  return (
    <Tabs defaultValue="0" className="gap-3 rounded-xl border bg-card p-3">
      <TabsList className="h-auto max-w-full flex-wrap justify-start group-data-[orientation=horizontal]/tabs:h-auto">
        {tabs.map(({ value, label }) => (
          <TabsTrigger key={value} value={value} className="h-8 flex-none px-3 text-muted-foreground">
            {label}
          </TabsTrigger>
        ))}
      </TabsList>
      {tabs.map(({ value, content }) => (
        <TabsContent key={value} value={value} className="min-w-0">
          {content}
        </TabsContent>
      ))}
    </Tabs>
  )
}

export function Variant({ children }: MdxProps<'label'>) {
  return <div className="grid min-w-0 gap-3">{children}</div>
}
