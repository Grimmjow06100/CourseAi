import type { ComponentProps } from 'react'
import { Progress as ProgressPrimitive } from 'radix-ui'
import { cn } from '@/shared/lib/cn'

function Progress({
  className,
  value = 0,
  ...props
}: Omit<ComponentProps<typeof ProgressPrimitive.Root>, 'value'> & { value?: number }) {
  return (
    <ProgressPrimitive.Root
      data-slot="progress"
      value={value}
      className={cn('h-1.5 w-full overflow-hidden rounded-full bg-muted', className)}
      {...props}
    >
      <ProgressPrimitive.Indicator
        data-slot="progress-indicator"
        className={cn('h-full rounded-full transition-[width]', value >= 100 ? 'bg-success' : 'bg-brand')}
        style={{ width: `${value}%` }}
      />
    </ProgressPrimitive.Root>
  )
}

export { Progress }
