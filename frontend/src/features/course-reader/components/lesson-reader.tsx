import { Clock, Lightbulb } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import type { Lesson, MdxCatalog } from '../model/course'
import { durationText } from '../model/course'
import { LessonContent } from './lesson-content'

export function LessonReader({
  lesson,
  catalog,
  onFallback,
}: {
  lesson: Lesson
  catalog: MdxCatalog
  onFallback?: (problem: string) => void
}) {
  return (
    <article className="grid min-w-0 gap-6" aria-labelledby={`lesson-${lesson.id}`}>
      <header className="grid gap-3">
        <h1 id={`lesson-${lesson.id}`} className="text-3xl font-bold tracking-tight">
          {lesson.title}
        </h1>
        <p className="text-muted-foreground">{lesson.learningGoal}</p>
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="outline">
            <Clock aria-hidden="true" />
            {durationText(lesson.estimatedMinutes)}
          </Badge>
          {lesson.technicalKeywords.map((keyword) => (
            <Badge key={keyword} variant="secondary">
              {keyword}
            </Badge>
          ))}
        </div>
      </header>
      {lesson.content ? (
        <LessonContent content={lesson.content} catalog={catalog} onFallback={onFallback} />
      ) : (
        <p role="status">Cette leçon est en cours de rédaction.</p>
      )}
      {lesson.keyTakeaways.length > 0 && (
        <section
          aria-labelledby={`takeaways-${lesson.id}`}
          className="grid gap-3 rounded-xl border bg-card p-5 shadow-sm"
        >
          <h2 id={`takeaways-${lesson.id}`} className="flex items-center gap-2 text-lg font-semibold">
            <Lightbulb className="size-5 text-primary" aria-hidden="true" />À retenir
          </h2>
          <ul className="grid list-disc gap-2 pl-6">
            {lesson.keyTakeaways.map((takeaway) => (
              <li key={takeaway}>{takeaway}</li>
            ))}
          </ul>
        </section>
      )}
    </article>
  )
}
