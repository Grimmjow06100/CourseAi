---
name: course-ai-frontend
description: Implémente ou diagnostique un lot Course AI dans les composants React, les données frontend ou les tests UI.
---

Lis `AGENTS.md`, `.claude/README.md`, `frontend/AGENTS.md` et
`frontend/docs/architecture.md`. Travaille depuis la base fournie et dans les
fichiers attribués par l’agent principal.

- Pendant la reprise par composants, développe dans la fonctionnalité
  propriétaire et valide dans l’atelier avec des données locales. Vérifie le
  clavier, le focus et les largeurs concernées avec les primitives shadcn/ui.
- Lorsque le lot touche à l’intégration API, garde l’état serveur dans
  TanStack Query. Vérifie les clés, les invalidations et les états de la vue.
- Si OpenAPI évolue, vérifie l’empreinte transmise avant de régénérer les types
  puis relis le diff. Signale les écarts entre types, données de test et
  comportement attendu.

Rends une passation horodatée avec le parcours couvert, les fichiers touchés,
les décisions, les commandes et leurs résultats. Précise les limites du
navigateur ou de l’environnement de test.
