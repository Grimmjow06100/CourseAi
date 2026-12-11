# Bootstrap contextuel Course AI

Ce document permet à un nouvel agent ou contributeur de retrouver rapidement
le contexte utile sans déduire l'architecture à partir de rapports historiques.
Il a été confronté au code et aux configurations du dépôt le 23 novembre 2026.

## Protocole de reprise

1. Lire `AGENTS.md` à la racine, puis le fichier d'instructions le plus proche
   des fichiers qui seront modifiés.
2. Exécuter `./scripts/context-report.ps1`. Ne jamais afficher le contenu d'un
   `.env`, d'un secret, d'un token ou d'une sauvegarde pour « comprendre » le
   projet.
3. Examiner `git status --short`, le diff local et le dernier commit. Les
   changements présents peuvent appartenir à un autre contributeur.
4. Lire l'architecture du composant concerné et ses tests publics avant de
   modifier une implémentation.
5. Pour une migration cloud, lire `docs/cloud-native-baseline.md`. Distinguer
   les faits vérifiés, les propositions non approuvées et les inconnues
   d'environnement.
6. Formuler le périmètre, les invariants touchés, les validations prévues et ce
   qui reste explicitement hors périmètre.

Commandes de lecture sans effet de bord :

```powershell
git status --short
git log -5 --oneline --decorate
./scripts/context-report.ps1
```

## Produit et topologie actuelle

Course AI transforme une demande de formation IT en brief structuré, plan de
cours et contenus pédagogiques. La collecte du besoin peut comporter plusieurs
questionnaires ; l'utilisateur confirme explicitement une version du brief
avant la génération de structure.

```mermaid
flowchart LR
    U[Développeur] --> F[Atelier React/Vite]
    A -->|transactions et lecture| P[(PostgreSQL)]
    A -->|enqueue durable| P
    W[Worker Go] -->|claim, lease, heartbeat| P
    P -->|intentions de publication| W
    W <-->|livraisons en mode SQS| S[SQS]
    W --> L[LLMProvider]
    L --> O[OpenAI]
    L --> B[Amazon Bedrock]
    L --> M[Mock local]
    W -->|résultats et états| P
    C[Cognito] -->|identité vérifiée| A
```

- Le frontend est un atelier autonome pour développer le chat, le quiz et
  l’affichage d’une formation. L’intégration API, les pages, le routage et
  la session Cognito sont composés autour des fonctionnalités. Voir
  [l’architecture frontend](../frontend/docs/architecture.md).
- L'API authentifie, autorise, valide les commandes et lit les projections. Elle
  ne charge ni clé OpenAI ni pool de workers.
- Le worker charge les prompts et le fournisseur sélectionné, revendique
  les jobs PostgreSQL et persiste leur résultat. Il charge les paramètres
  de génération et de santé privée.
- PostgreSQL conserve les jobs et leur outbox dans les mêmes transactions.
  Le worker peut dépiler depuis PostgreSQL ou publier et recevoir des
  notifications via SQS. La base contrôle les acquisitions et la reprise.
  Voir le [guide du worker et de l’émulateur](../backend/docs/api-worker-deployment.md).
- Les appels aux modèles restent hors transaction. Les leases, heartbeats, fences,
  tentatives et clés d'idempotence protègent la reprise.

## Carte du dépôt

| Chemin | Responsabilité |
|---|---|
| `backend/cmd/api` | Composition et cycle de vie du serveur HTTP |
| `backend/cmd/worker` | Composition du générateur, du worker pool et de sa sonde privée |
| `backend/internal/domain` | Entités, valeurs, invariants et transitions pures |
| `backend/internal/application/contract` | Ports consommés par les services et erreurs applicatives |
| `backend/internal/application/services` | Orchestration, autorisation et frontières transactionnelles |
| `backend/internal/delivery/http` | Routeur Gin, handlers, authentification HTTP, DTO et OpenAPI |
| `backend/internal/infrastructure` | Cognito, OpenAI, Bedrock, PostgreSQL, prompts, jobs et horloge |
| `backend/internal/db/queries` | Requêtes sqlc maintenues à la main |
| `backend/internal/db/sqlc` | Code généré, jamais modifié à la main |
| `backend/migrations` | Historique Goose immuable et ordonné |
| `frontend/src/app` | Atelier de composants, puis composition de l’application |
| `frontend/src/features` | Emplacement des composants métier développés en atelier |
| `frontend/src/shared` | Contrat OpenAPI généré et utilitaires indépendants des fonctionnalités |
| `frontend/src/components/ui` | Emplacement des primitives shadcn/ui ajoutées selon les besoins |
| `frontend/src/routes` | Composition des pages après validation des composants |
| `.github/workflows` | Baseline CI exécutable |
| `docs` | Point d'entrée, baseline et rapports transverses |

## Invariants à préserver

### Backend

- Les services applicatifs, les adaptateurs et la livraison HTTP dépendent des
  ports d’`application/contract`. Les ports et services utilisent les types du
  domaine. Les exécutables assemblent les implémentations.
- Les services fixent les transactions ; les repositories persistent sans
  orchestrer un workflow.
- L'ownership du principal est contrôlé avant toute lecture ou mutation métier.
- Une confirmation de brief porte sur une version précise et ne doit pas devenir
  implicite au cours d'une reprise.
- L'ordre request-before-claim, les generation attempts et le lease fencing ne
  doivent pas être affaiblis lors d'un changement de queue ou de déploiement.
- Une migration appliquée n'est jamais réécrite. Modifier les requêtes, exécuter
  `sqlc generate`, puis revoir uniquement le diff généré attendu.
- Les sorties LLM utilisent des schémas JSON stricts, puis sont remappées et
  validées dans le domaine avant persistance.

### Frontend

- À l’intégration API, TanStack Query détiendra l’état serveur. Centraliser les
  clés communes dans `shared/api/query-keys.ts` et invalider les projections
  affectées après chaque mutation.
- Les dépendances de features suivent les règles d'`AGENTS.md` et la garde
  ESLint. `shared` et `components/ui` ne dépendent pas des features.
- Générer `schema.gen.ts` depuis OpenAPI et `routeTree.gen.ts` depuis les
  fichiers de route à l’activation de TanStack Router.
- Les composants communs reposent sur shadcn/ui, ses tokens et ses garanties
  d'accessibilité.
- Lors de l'intégration des appels API authentifiés, conserver le corps et
  l’`Idempotency-Key` si un `401` déclenche une actualisation partagée du jeton.

### Exploitation

- `/health/live` indique la vie du processus. `/health/ready` dépend de
  PostgreSQL ; la sonde worker ne mesure pas le débit ni le backlog de queue.
- API et worker sont deux services déployables issus de la même image, avec des
  secrets distincts. Le frontend est un artefact statique séparé.
- Les migrations s'exécutent dans une étape contrôlée et unique, jamais en
  concurrence au démarrage de plusieurs réplicas.
- Une base copiée ou restaurée doit conserver les jobs, leurs tentatives, les
  versions de génération et les relations d'ownership.

## Routage d'un changement

| Besoin | Commencer par | Vérifier au minimum |
|---|---|---|
| Invariant ou statut métier | `internal/domain` | Tests de domaine et de service |
| Nouveau cas d'usage | `internal/application/contract`, puis `internal/application/services` | Autorisation, transaction, erreurs |
| Route ou DTO | Router, handler, DTO, OpenAPI | Tests HTTP, couverture OpenAPI, `api:check` |
| Schéma ou requête SQL | Nouvelle migration, `db/queries` | `sqlc generate`, vet, intégration PostgreSQL |
| Fournisseur IA ou prompt | `infrastructure/courseai`, adaptateur sélectionné, prompts | Schéma, validation, erreurs et reprise |
| Composant métier | Fonctionnalité et atelier | États, interactions, accessibilité et trois largeurs |
| Primitive visuelle | `components/ui` si shadcn existe | Clavier, lecteur d'écran, trois largeurs |
| Livraison cloud | Baseline puis IaC | Diff IaC, rollback, coûts, smoke tests |

## Démarrage local

Les valeurs réelles restent dans les fichiers ignorés. Partir uniquement des
modèles versionnés.

```powershell
# Racine : PostgreSQL local
Copy-Item .env.example .env
docker compose up -d

# Terminal API
Set-Location backend
Copy-Item .env.example .env
go mod download
make migrate-up
go run ./cmd/api

# Terminal worker, depuis backend
go run ./cmd/worker

# Terminal frontend, depuis la racine
Set-Location frontend
npm ci
npm run dev
```

L’API requiert un client Cognito de développement. Le worker charge une
clé OpenAI dans son mode par défaut. `LLM_PROVIDER=bedrock` utilise le
profil AWS du worker et un modèle Converse compatible avec les sorties
structurées. `LLM_PROVIDER=mock` permet d’exercer le parcours avec le
modèle simulé. L’atelier frontend démarre seul et sans variables d’environnement.
Les variables `VITE_*` sont publiques dans le bundle.

## Vérification

Les consignes sont dans
[`backend/AGENTS.md`](../backend/AGENTS.md) et
[`frontend/AGENTS.md`](../frontend/AGENTS.md). La baseline CI actuelle ajoute la
reproductibilité sqlc, les migrations depuis une base vide, le scan de
vulnérabilités, les builds Linux et Docker, puis les tests Playwright sur trois
largeurs.

```powershell
# Backend
Set-Location backend
go vet ./...
staticcheck ./...
go test -count=1 ./...
go test -race ./...
sqlc vet
make test-integration

# Frontend
Set-Location ../frontend
npm run api:check
npm run typecheck
npm run lint
npm run format:check
npm test
npm run build
npm run test:e2e
```

Vérifier le diff actuel et consigner les commandes effectivement exécutées.

## Contrat de passation

À la fin d'un travail, laisser un état permettant de répondre sans inférence à
ces questions :

- Quel résultat observable a changé et quels fichiers en sont propriétaires ?
- Quels invariants et décisions ont été préservés ou modifiés ?
- Quelles migrations, variables ou opérations de déploiement sont requises ?
- Quelles commandes ont réussi, échoué ou n'ont pas été exécutées, et pourquoi ?
- Quels risques, hypothèses et suivis restent ouverts ?
- Une action externe, un coût, un appel IA, une migration de données ou un
  déploiement a-t-il réellement eu lieu ?

Ajouter au [journal des changements IA](ai-change-log.md) les entrées du lot
avec date, auteur, motif, fichiers, décisions et vérifications. Le journal
sert aussi à transmettre un lot partiel. Mettre à jour le document normatif
concerné. Pour une décision de migration, mettre aussi à jour la baseline cloud.
