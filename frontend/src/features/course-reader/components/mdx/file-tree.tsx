import { File, Folder } from 'lucide-react'
import { fileTree } from '../../model/file-tree'
import type { FileEntry } from '../../model/file-tree'
import type { MdxProps } from './mdx-props'

export function FileTree({ node }: MdxProps) {
  return (
    <div className="overflow-x-auto rounded-xl border bg-card p-4 font-mono text-sm">
      <Entries entries={fileTree(node)} />
    </div>
  )
}

function Entries({ entries }: { entries: FileEntry[] }) {
  return (
    <ul className="grid list-none gap-1.5 pl-0 [&_ul]:mt-1.5 [&_ul]:border-l [&_ul]:pl-5">
      {entries.map(({ name, comment, directory, children }) => (
        <li key={name}>
          <span className="flex items-center gap-2 whitespace-nowrap">
            {directory ? (
              <Folder className="size-4 flex-none text-primary" aria-label="Dossier" />
            ) : (
              <File className="size-4 flex-none text-muted-foreground" aria-label="Fichier" />
            )}
            {name}
            {comment && <span className="font-sans text-muted-foreground">{comment}</span>}
          </span>
          {children.length > 0 && <Entries entries={children} />}
        </li>
      ))}
    </ul>
  )
}
