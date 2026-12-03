# Architecture du frontend

Le seul écran actuel est un atelier de composants. `src/main.tsx` monte
`src/app/component-workbench.tsx` à la racine de Vite. L’atelier fournit un
point de montage pour examiner un composant avec des données locales.

## Responsabilités

| Emplacement           | Responsabilité                                                                                               |
| --------------------- | ------------------------------------------------------------------------------------------------------------ |
| `src/app/`            | Composition de l’atelier puis, lors de l’intégration, des providers, de la session et du cadre de navigation |
| `src/features/<nom>/` | Composants métier, interactions, formulaires, hooks et données de test de la fonctionnalité                  |
| `src/components/ui/`  | Primitives shadcn/ui ajoutées au fur et à mesure des besoins                                                 |
| `src/shared/`         | Utilitaires transverses et intégration API, dont `shared/api/schema.gen.ts` généré depuis OpenAPI            |
| `src/routes/`         | Composition des pages et validation des paramètres quand le routage sera introduit                           |
| `src/index.css`       | Tailwind, polices et tokens shadcn/ui                                                                        |

La garde ESLint contrôle les imports entre couches. `shared` et les primitives
UI restent indépendants des fonctionnalités, de l’application et des routes.
Une fonctionnalité n’importe ni `app` ni `routes`. Les dépendances de
fonctionnalités déjà autorisées sont `course-reader -> catalog -> generation`
et `course-reader -> generation`. Privilégier la composition depuis `app` ou
les routes pour assembler les fonctionnalités indépendantes.

## Ordre de reprise

1. Développer le chat, le quiz et l’affichage d’une formation comme composants
   autonomes. Garder les états d’interaction locaux, passer données et actions
   en props quand le composant peut ainsi être exercé avec des fixtures, et
   tester les interactions dans la fonctionnalité qui en est propriétaire.
2. Une fois les composants validés, ajouter les adaptateurs nécessaires à leur
   intégration. OpenAPI définit le contrat HTTP. TanStack Query porte l’état
   serveur, React Hook Form et Zod couvrent les formulaires et leur validation
   selon les besoins. Le backend reste l’autorité sur les statuts, les
   autorisations et la progression persistée.
3. Composer les écrans, activer TanStack Router et intégrer Clerk au niveau de
   l’application. Protéger les écrans privés et isoler le cache, les requêtes et
   les mutations par session. À la reprise du transport authentifié, préserver
   l’annulation, l’idempotence et la séparation des données privées.

## Vérification

Vitest et Testing Library vérifient le rendu et les interactions. Playwright
ouvre l’atelier aux largeurs de 390, 768 et 1440 pixels. Les contrôles CI
incluent la génération OpenAPI, TypeScript, ESLint, Prettier et le build Vite.

Les rapports de refonte et le guide Vercel de l’ancien client documentent
l’application précédente. Se référer au [README actuel](../README.md) pour
lancer l’atelier.
