# Course AI

Course AI est une application de generation de formations IT avec l'IA.

**Site en production : [www.courseai.site](http://www.courseai.site)**

## Reprendre le projet

Le point d'entrée pour un nouveau contributeur ou agent IA est
[`docs/README.md`](docs/README.md). Il donne l'ordre de lecture, les sources de
vérité et distingue les documents maintenus des audits historiques.

Pour capturer le contexte local sans lire de secrets :

```powershell
./scripts/context-report.ps1
```

Lire ensuite [`docs/context-bootstrap.md`](docs/context-bootstrap.md). Avant
tout travail de migration, utiliser la
[`baseline pré-migration cloud-native`](docs/cloud-native-baseline.md), qui
sépare les faits vérifiés, les propositions AWS et les décisions encore
ouvertes.

Le backend officiel du projet est le backend Go situe dans `backend/`.

## Etat actuel

Le backend Go contient aujourd'hui :

- un modele de domaine pour `Course`, `Module`, `Lesson` et `GenerationRequest` ;
- des contracts applicatifs pour les repositories, l'identite, les transactions et la generation IA ;
- une couche service avec autorisation par propriétaire, catalogue, commandes de generation et executeur de jobs ;
- une infrastructure PostgreSQL basee sur `pgx` ;
- un générateur de cours qui implémente `contract.CourseAIGenerator`, avec
  les fournisseurs OpenAI, Amazon Bedrock et mock ;
- une implementation `PromptStore` dans l'infrastructure ;
- des migrations SQL Goose ;
- une API HTTP Gin avec commandes asynchrones, statut de jobs, CORS et arret gracieux ;
- une queue PostgreSQL durable avec worker pool, leases, heartbeat, retries et reprise apres redemarrage ;
- des logs JSON structures pour chaque worker et chaque issue de job, avec correlation, tentative et duree ;
- une authentification Cognito avec ownership des demandes, jobs et formations ;
- une base PostgreSQL locale via Docker Compose.

Le worker assemble le générateur de cours, le fournisseur LLM sélectionné
et les prompts Markdown de `backend/prompts`.

## Stack

- Backend : Go, Gin, pgx, Goose
- Base de donnees : PostgreSQL 16
- Auth : Cognito et jeton d'accès bearer
- IA : OpenAI Responses API, Bedrock Converse et scénario local mock
- Frontend : React, Vite, TanStack Router/Query, OIDC, Tailwind et shadcn/ui dans `frontend/`
- Infra locale : Docker Compose pour PostgreSQL

## Structure du repo

```txt
.
├── backend/              # backend Go officiel
│   ├── cmd/api/          # point d'entree HTTP
│   ├── cmd/worker/       # execution des jobs et appels IA
│   ├── internal/         # code applicatif Go
│   │   ├── contract/     # interfaces entre couches
│   │   ├── domain/       # entites et regles metier pures
│   │   ├── service/      # use cases applicatifs
│   │   ├── infrastructure/
│   │   │   ├── auth/     # adaptateur Cognito et clés de signature
│   │   │   ├── clock/    # horloge systeme
│   │   │   ├── http/     # Gin router, handlers, DTOs, middlewares
│   │   │   ├── courseai/ # générateur de cours et port LLMProvider
│   │   │   ├── mockllm/  # scénario de génération local
│   │   │   ├── openai/   # adaptateur Responses API
│   │   │   ├── postgres/ # repositories pgx et unit of work
│   │   │   └── prompts/  # implementation PromptStore
│   │   ├── config/       # chargement des variables d'environnement
│   │   └── db/           # ouverture du pool PostgreSQL et code sqlc genere
│   ├── docs/             # architecture et onboarding backend
│   ├── migrations/       # migrations Goose
│   ├── prompts/          # prompts IA .prompt.md
│   ├── .env.example      # variables attendues par le backend Go
│   └── README.md         # documentation backend detaillee
├── frontend/             # frontend React/Vite
├── docker-compose.yml    # PostgreSQL local
├── .env.example          # variables Docker Compose locales
├── docs/ai-change-log.md # historique des changements IA
└── README.md
```

## Prerequis

- Go 1.27.4 ou ultérieur
- Docker Desktop
- Goose CLI pour les migrations
- Une clé OpenAI valide pour le mode OpenAI
- Un profil AWS authentifié et un modèle compatible Converse et Structured Outputs pour le mode Bedrock. [Configuration du worker](backend/README.md#générer-avec-amazon-bedrock)
- Node.js 24.x pour l’atelier frontend

Installer Goose si besoin :

```powershell
go install github.com/pressly/goose/v3/cmd/goose@latest
```

## Installation locale

Depuis la racine du projet :

```powershell
Copy-Item .env.example .env
docker compose up -d
```

PostgreSQL 18 utilise le volume `postgres18_data`, monté sur
`/var/lib/postgresql`. Pour reprendre les données d’un ancien volume
`postgres_data` créé avec PostgreSQL 16 ou 17, démarrez une copie avec sa
version d’origine et exportez la base avec `pg_dump`. Restaurez le dump dans
PostgreSQL 18 et conservez l’ancien volume jusqu’à validation de la reprise.

Puis cote backend Go :

```powershell
cd backend
Copy-Item .env.example .env
go mod download
make migrate-up
go run ./cmd/api
```

Dans un second terminal depuis `backend`, lancer `go run ./cmd/worker`. Les deux services utilisent la meme base PostgreSQL. Le worker expose sa sante sur le port 8081 ; l’API reste disponible quand le worker est arrete.

Le [guide de deploiement API/worker](backend/docs/api-worker-deployment.md) detaille les deux services Railway, leurs variables et la bascule.

L'API demarre par defaut sur :

```txt
http://localhost:8080
```

L’atelier frontend peut démarrer indépendamment du backend :

```powershell
cd frontend
npm ci
npm run dev
```

Ouvrir `http://localhost:5173`. L’atelier sert à valider les composants de chat,
de quiz et d’affichage des formations avant de construire les pages, le routage
et l’authentification. Voir le [guide frontend](frontend/README.md).

Healthcheck :

```txt
GET http://localhost:8080/health
```

Documentation interactive et contrat OpenAPI :

```txt
Swagger UI :    http://localhost:8080/docs
OpenAPI JSON :  http://localhost:8080/docs/openapi.json
```

La spécification documente toutes les routes, leurs paramètres, payloads, réponses, statuts asynchrones et erreurs. Un test compare automatiquement ce contrat avec les routes enregistrées dans Gin afin d'éviter qu'un nouvel endpoint reste non documenté.

## Variables d'environnement

A la racine du projet, pour PostgreSQL local :

```env
POSTGRES_USER=course_ai
POSTGRES_PASSWORD=course_ai_password
POSTGRES_DB=course_ai
POSTGRES_PORT=5433
```

Dans `backend/.env` :

```env
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=postgresql://course_ai:course_ai_password@localhost:5433/course_ai?sslmode=disable
DB_HOST=localhost
DB_PORT=5433
DB_NAME=course_ai
DB_USER=course_ai
DB_PASSWORD=course_ai_password
DB_SSLMODE=disable
DB_MAX_CONNS=10
DB_MIN_CONNS=1
DB_MAX_CONN_IDLE_TIME=30m
DB_MAX_CONN_LIFETIME=1h
DB_HEALTH_CHECK_PERIOD=1m
GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgresql://course_ai:course_ai_password@localhost:5433/course_ai?sslmode=disable
GOOSE_MIGRATION_DIR=./migrations
LLM_PROVIDER=openai
PROMPTS_DIR=./prompts
COGNITO_ISSUER=https://cognito-idp.eu-north-1.amazonaws.com/eu-north-1_EXAMPLE
COGNITO_CLIENT_ID=replace-with-public-app-client-id
OPENAI_API_KEY=sk-your-api-key
CORS_ALLOWED_ORIGINS=http://localhost:5173,https://localhost:5173
GENERATION_WORKER_ENABLED=true
GENERATION_WORKER_CONCURRENCY=1
OPENAI_MAX_RETRIES=0
HTTP_MAX_BODY_BYTES=65536
GENERATION_MAX_ACTIVE_PER_USER=2
GENERATION_MAX_DAILY_PER_USER=10

```

Le worker demande `OPENAI_API_KEY` et `OPENAI_MODEL` en mode `openai`.
Pour tester le parcours de génération avec des réponses déterministes,
utiliser `LLM_PROVIDER=mock`. [Démarrage du worker mock](backend/README.md#générer-localement-avec-le-fournisseur-mock)

## Routes HTTP

La référence détaillée et directement testable se trouve dans Swagger UI. La liste suivante sert d'aperçu rapide.

Toutes les routes metier `/api` exigent un jeton d'accès Cognito dans `Authorization: Bearer <token>`. `/health`, `/health/live`, `/health/ready` et les preflights CORS restent publics.

`GET /api/session` vérifie le jeton et retourne `204` si la session est
acceptée. Voir [la connexion locale de la SPA](frontend/README.md#connexion-cognito).

Catalogue de cours :

```http
GET    /api/courses
GET    /api/courses/:courseID
DELETE /api/courses/:courseID
GET    /api/courses/:courseID/modules
GET    /api/modules/:moduleID
GET    /api/modules/:moduleID/lessons
GET    /api/lessons/:lessonID
GET    /api/lessons/:lessonID/solutions
```

Generation IA :

```http
GET  /api/generations
POST /api/generations
POST /api/generations/:requestID/requirements/answers
POST /api/generations/:requestID/requirements/confirm
POST /api/generations/:requestID/structure
POST /api/generations/:requestID/structure/retry
POST /api/generations/lessons/:lessonID/content
POST /api/generations/modules/:moduleID/contents
GET  /api/generations/:requestID/status
GET  /api/generations/:requestID/result
POST /api/generations/:requestID/retry
DELETE /api/generations/:requestID
GET  /api/generation-jobs/:jobID
```

`POST /api/generations` persiste la demande, sa session de collecte et un job d'analyse, puis retourne immediatement `202 Accepted`. L'analyse peut produire plusieurs questionnaires bornes avant de proposer un brief a confirmer.
`POST /api/generations/:requestID/requirements/answers` valide et persiste les reponses du round courant, puis enfile un nouveau job d'analyse. Les valeurs envoyees doivent correspondre au type et aux options de chaque question.
`POST /api/generations/:requestID/requirements/confirm` fige exactement la version courante du brief et enfile atomiquement le job d'architecture.
`POST /api/generations/:requestID/structure` enfile la formation, ses modules et le plan des lessons a partir du brief deja confirme. Cette route ne prend pas de body et ne genere pas le contenu Markdown.
`POST /api/generations/:requestID/structure/retry` relance uniquement l'etape structure sur une request `failed` dont l'echec vient de `architecture_generation` ou `lesson_plan_generation`; la route ne prend pas de body et les donnees partielles sont supprimees avant relance.
`POST /api/generations/lessons/:lessonID/content` et `POST /api/generations/modules/:moduleID/contents` retournent aussi `202`; suivre leur etat avec `GET /api/generation-jobs/:jobID`.

Le header `Idempotency-Key` est recommande sur `POST /api/generations` et est limité à un seul propriétaire authentifié. Toutes les migrations Goose, jusqu'a la migration la plus récente du dossier `backend/migrations` (`00018_neutral_ownership.sql` au moment de cette mise à jour), doivent être appliquées avant le démarrage.

## Exemples rapides

Pour appeler une route métier, fournir un jeton d'accès Cognito :

```http
Authorization: Bearer <access-token>
```

Demarrer l'analyse asynchrone d'une demande de formation :

```http
POST /api/generations
Content-Type: application/json

{
  "prompt": "Je veux apprendre Docker pour deployer une API backend."
}
```

Repondre aux questions retournees lorsque `pipelineStatus` vaut `awaiting_clarification` :

```http
POST /api/generations/:requestID/requirements/answers
Content-Type: application/json

{
  "roundId": "uuid",
  "requirementsVersion": 4,
  "answers": [
    { "questionId": "current-level", "selectedValues": ["beginner"] },
    { "questionId": "deployment-context", "text": "Une API Go en production" }
  ]
}
```

Le backend enfile un nouveau job d'analyse qui met a jour le brief, detecte les contradictions et decide s'il faut un autre questionnaire. Il ne confirme jamais implicitement le brief.

Le polling de `GET /api/generations/:requestID/status` expose `analysis`, `requirements.draftBrief`, le questionnaire actif et `actionRequired`. Lorsque `actionRequired.type` vaut `confirm_requirements`, confirmer la version proposee :

```http
POST /api/generations/:requestID/requirements/confirm
Content-Type: application/json

{ "requirementsVersion": 6 }
```

La confirmation retourne le `jobId` du job d'architecture. La request de generation n'a pas de pourcentage artificiel : suivre `pipelineStatus`, `currentStep`, `requirements.status`, les jobs et `actionRequired`.

Reenfiler la structure deja confirmee, si necessaire :

```http
POST /api/generations/:requestID/structure
```

Relancer uniquement la structure apres un echec `architecture_generation` ou `lesson_plan_generation` :

```http
POST /api/generations/:requestID/structure/retry
```
Generer le contenu d'une lesson :

```http
POST /api/generations/lessons/:lessonID/content
```

Generer le contenu de toutes les lessons d'un module :

```http
POST /api/generations/modules/:moduleID/contents
```

Lister les cours :

```http
GET /api/courses?page=1&pageSize=20&search=docker&orderBy=created_at&orderDirection=desc
```

## Migrations

Appliquer les migrations depuis `backend/` :

```powershell
make migrate-up
```

Rollback d'une migration :

```powershell
make migrate-down
```

Afficher le statut :

```powershell
make migrate-status
```

## Commandes utiles

Depuis `backend/` :

```powershell
make test
make test-race
make test-integration
make test-all
go run ./cmd/api
go fmt ./...
```

Les tests unitaires sont colocalises avec les packages Go. Les tests qui utilisent la base reelle sont regroupes dans `backend/tests/integration/postgres`; `make test-integration` les active explicitement et utilise la base definie par `DATABASE_URL`.

Depuis la racine :

```powershell
docker compose up -d
docker compose down
```


## Historique du site

Le [guide de livraison](docs/site-refactor-release.md) et la [documentation de
refonte](frontend/docs/site-refactor.md) décrivent l’application précédente.

