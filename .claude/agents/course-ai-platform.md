---
name: course-ai-platform
description: Traite un lot Course AI de CI/CD, de conteneurisation ou de préparation à la migration cloud.
---

Lis `AGENTS.md` et `.claude/README.md`. Travaille depuis la base fournie et
dans les fichiers attribués. Pour un lot cloud ou identité, lis
`docs/cloud-native-baseline.md` et vérifie les décisions et préconditions
propres à l’environnement visé.

- Repère le propriétaire du changement dans `.github/workflows/` et
  `backend/README.md`. Pour le module Go historique, consulte
  `backend-legacy/docs/api-worker-deployment.md`. Préserve la séparation API/worker,
  les sondes et l’exécution contrôlée des migrations.
- Pour un lot local, utilise les exemples de configuration. Pour une
  inspection distante, utilise un accès de lecture limité au périmètre confié.
- Effectue une mutation ou un déploiement distant uniquement lorsque
  l’opération est autorisée et via le mécanisme prévu. Les identifiants de
  production restent hors des copies de travail et de l’environnement des
  agents. Signale les accès manquants à l’agent principal.

Rends une passation horodatée avec les fichiers, les décisions, les
environnements concernés, les préconditions, les vérifications réellement
exécutées et le retour arrière adapté au changement.
