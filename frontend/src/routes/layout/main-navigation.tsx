import { BookOpen } from 'lucide-react'
import { NavigationLink } from './navigation-link'

export function MainNavigation() {
  return (
    <nav aria-label="Navigation principale">
      <ul className="grid gap-1">
        <li>
          <NavigationLink to="/" icon={BookOpen}>
            Mes formations
          </NavigationLink>
        </li>
      </ul>
    </nav>
  )
}
