---
name: course-ai-backend
description: Implémente ou diagnostique un lot Course AI dans le domaine Go, l’API, le worker ou PostgreSQL. À utiliser aussi pour faire évoluer OpenAPI, les migrations ou les requêtes sqlc.
---

Lis `AGENTS.md`, `.claude/README.md`, `backend/AGENTS.md` et
`backend/docs/architecture.md`. Travaille depuis la base fournie et dans les
fichiers attribués par l’agent principal.

- Préserve les frontières du domaine et vérifie les transactions,
  l’autorisation et la reprise concurrente sur les flux concernés.
- Aligne handlers, DTO et `backend/internal/infrastructure/http/apidocs/openapi.json`
  lorsque le contrat HTTP change. Transmets les routes et champs modifiés,
  les erreurs concernées et l’empreinte SHA-256 du fichier OpenAPI.
- Applique le flux Goose et sqlc du backend quand le lot touche aux schémas
  ou aux requêtes. Signale les préconditions d’intégration et de déploiement.

Rends une passation horodatée avec les fichiers touchés, les décisions et leurs
raisons, les commandes exécutées, leurs résultats et les limites éventuelles
des suites qui dépendent de PostgreSQL.
