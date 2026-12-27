import { useState } from 'react'
import { Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { NewRequest } from '@/features/generation/components/new-request'
import { RequestView } from '@/features/generation/components/request-view'
import type { CourseLinkProps } from '@/features/generation/components/tracking-view'
import type { GenerationTransport } from '@/features/generation/api/generation-api'

export function GenerationPlayground({
  transport,
  openCourse,
}: {
  transport: GenerationTransport
  openCourse: (courseId: string) => void
}) {
  const [requestId, setRequestId] = useState<string>()
  // The workbench has no address of its own for a course: its links only open the reader.
  const [CourseLink] = useState(
    () =>
      function WorkbenchCourseLink({ courseId, className, children }: CourseLinkProps) {
        return (
          <button type="button" className={className} onClick={() => openCourse(courseId)}>
            {children}
          </button>
        )
      },
  )

  if (!requestId) return <NewRequest transport={transport} onStarted={setRequestId} />

  const restart = () => setRequestId(undefined)
  return (
    <div className="grid gap-6">
      <div>
        <Button type="button" variant="outline" onClick={restart}>
          <Plus aria-hidden="true" />
          Recommencer
        </Button>
      </div>
      <RequestView
        transport={transport}
        requestId={requestId}
        CourseLink={CourseLink}
        newRequest={
          <Button type="button" onClick={restart}>
            Nouvelle formation
          </Button>
        }
      />
    </div>
  )
}
