import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { Trash2 } from 'lucide-react'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { RequestAlert } from './messages'

/** Deletes after a confirmation. The dialog stays open when the API refuses, with its reason. */
export function DeleteButton({
  name,
  description,
  action,
  remove,
}: {
  name: string
  description: string
  action: string
  /** Resolves once the lists are up to date. */
  remove: () => Promise<void>
}) {
  const [open, setOpen] = useState(false)
  const removal = useMutation({ retry: false, mutationFn: remove })

  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => {
        if (removal.isPending) return
        removal.reset()
        setOpen(next)
      }}
    >
      <AlertDialogTrigger asChild>
        <Button
          type="button"
          variant="ghost"
          className="size-11 text-muted-foreground"
          aria-label={`Supprimer ${name}`}
        >
          <Trash2 aria-hidden="true" />
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogTitle>Supprimer « {name} » ?</AlertDialogTitle>
        <AlertDialogDescription>{description}</AlertDialogDescription>
        {removal.error && <RequestAlert error={removal.error} />}
        <AlertDialogFooter>
          <AlertDialogCancel disabled={removal.isPending}>Garder</AlertDialogCancel>
          <AlertDialogAction
            disabled={removal.isPending}
            onClick={(event) => {
              event.preventDefault()
              removal.mutate()
            }}
          >
            <Trash2 aria-hidden="true" />
            {removal.isPending ? 'Suppression…' : action}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
