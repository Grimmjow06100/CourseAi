---
name: course-ai-backend
description: Implémente ou diagnostique un lot Course AI dans l’API Spring Boot, le worker Go ou PostgreSQL. À utiliser aussi pour faire évoluer OpenAPI ou les migrations Flyway.
---

Lis `AGENTS.md`, `.claude/README.md`, `backend/AGENTS.md` et
`backend/README.md`. Travaille depuis la base fournie et dans les
fichiers attribués par l’agent principal.

- Préserve les frontières des features Spring (`catalog`, `generation`,
  `identity`) et vérifie les transactions, l’ownership, l’outbox, l’inbox
  et la reprise concurrente sur les flux concernés.
- Aligne contrôleurs, records et
  `backend/api/src/main/resources/static/openapi.json` lorsque le contrat
  HTTP change. Transmets les routes et champs modifiés, les erreurs
  concernées et l’empreinte SHA-256 du fichier OpenAPI.
- Ajoute les évolutions de schéma en nouvelles versions Flyway dans
  `backend/api/src/main/resources/db/migration/`, sans modifier une version
  appliquée. Garde les appels LLM dans le worker Go (`backend/workers/`).
- Une feature Java se range en sous-packages par responsabilité :
  `controller`, `service`, `repository`, `config`, `messaging` et `model`.
  Les contrôleurs restent package-private ; les types et méthodes échangés
  entre couches sont publics. Après tout déplacement ou renommage, compile
  et lance les tests avant de conclure.
- Ne restaure jamais un fichier depuis une copie de travail sans l’avoir
  comparé à l’état courant : une copie ancienne peut effacer des correctifs.

Vérifie avec `mvnw test` depuis `backend/api/` (Java 25) et `go test ./...`
depuis `backend/workers/`. Rends une passation horodatée avec les fichiers
touchés, les décisions et leurs raisons, les commandes exécutées, leurs
résultats et les limites des suites qui dépendent de PostgreSQL.
