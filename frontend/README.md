# Course AI Frontend

Le frontend redémarre avec un atelier local pour développer et valider les
composants de chat, de quiz et d’affichage d’une formation. La composition des
pages, le routage et l’authentification viendront après leur validation.

## Démarrer

Depuis `frontend/`, avec Node.js 24.x :

```powershell
npm ci
npm run dev
```

Ouvrir `http://localhost:5173`. L’atelier démarre sans fichier `.env`, sans
backend et sans compte Clerk.

## Développer un composant

1. Créer la fonctionnalité dans `src/features/<nom>/` et y garder le composant,
   ses données de test et ses tests.
2. Monter le composant dans `src/app/component-workbench.tsx` avec les données
   nécessaires pour exercer ses états et ses interactions.
3. Valider l’affichage et les interactions au clavier, sur mobile, tablette et
   desktop. Tester les états utiles au composant, par exemple l’envoi et l’échec
   pour le chat, la correction pour le quiz et le contenu partiel pour la formation.

[Architecture et ordre d’intégration](docs/architecture.md)

## Stack et vérification

React 19, TypeScript strict, Vite, Tailwind CSS 4, shadcn/ui et Geist forment le
socle. TanStack Query, TanStack Router, Clerk, React Hook Form et Zod restent
disponibles pour les étapes qui en ont besoin.

```powershell
npm run typecheck
npm run lint
npm run format:check
npm test
npm run build
npx playwright install chromium
npm run test:e2e
```

`npm run api:generate` génère `src/shared/api/schema.gen.ts` depuis l’OpenAPI du
backend Go. `npm run api:check` vérifie la reproductibilité de ce fichier.
