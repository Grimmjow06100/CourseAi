# Course AI Backend Go

Backend Go officiel de Course AI.

Le module Go fournit deux services. `cmd/api` expose HTTP et vérifie les jetons Cognito. `cmd/worker` exécute la génération et maintient les jobs. PostgreSQL conserve les jobs et leur outbox. Le worker peut dépiler depuis PostgreSQL ou utiliser SQS pour les livraisons.

## Stack backend

- Go 1.27.4 ou ultérieur
- Gin pour HTTP
- pgx/pgxpool pour PostgreSQL
- Goose pour les migrations SQL
- Cognito pour l'authentification bearer
- OpenAI Responses API et Amazon Bedrock Converse avec Structured Outputs
- Architecture par couches : `domain`, `contract`, `service`, `infrastructure`

## Installation

Depuis la racine du projet, demarrer PostgreSQL :

```powershell
Copy-Item .env.example .env
docker compose up -d
```

Puis dans ce dossier :

```powershell
cd backend
Copy-Item .env.example .env
go mod download
make tools
make migrate-up
go run ./cmd/api
```

Dans un second terminal, depuis `backend`, lancer `go run ./cmd/worker`. Son serveur de sante utilise le port 8081 par defaut.

Pour le mode SQS local, utiliser le [lanceur AWS Emulator](docs/api-worker-deployment.md#exécuter-le-worker-avec-aws-emulator) après les migrations.

`make tools` installe les versions attendues de sqlc et Goose ainsi que `govulncheck`. Goose est compile avec le driver PostgreSQL et sans les drivers inutilises. Le fichier `.env` fournit deja `GOOSE_DRIVER`, `GOOSE_DBSTRING` et `GOOSE_MIGRATION_DIR` : utiliser alors `goose up` ou les targets `make migrate-*`. Ne pas ajouter une seconde fois `postgres DATABASE_URL` sur la meme commande, sinon Goose interprete `postgres` comme le nom de la commande.

Serveur local :

```txt
http://localhost:8080
```

## Documentation API

Une spécification OpenAPI 3 exhaustive est embarquée dans le binaire et servie par Gin :

```txt
Swagger UI :     http://localhost:8080/docs
OpenAPI JSON :   http://localhost:8080/docs/openapi.json
```

L'interface Swagger permet d'inspecter les schémas, les exemples, les codes d'erreur et d'exécuter les requêtes contre l'hôte courant. Utiliser le bouton `Authorize` avec un jeton d'accès Cognito. Les routes de documentation ne sont pas enregistrees lorsque `APP_ENV=production`.

Le test `TestOpenAPIDocumentCoversEveryPublicRoute` compare les opérations documentées aux routes Gin. Il échoue lorsqu'une route métier est ajoutée ou supprimée sans mettre à jour `internal/delivery/http/apidocs/openapi.json`.

## Variables d'environnement

Voir `.env.example` pour la liste complete.

`internal/config/config.go` est l'unique point de chargement des variables applicatives. Il utilise `github.com/caarlos0/env/v11` avec des structures imbriquees et des tags `env`, `envDefault` et `envSeparator`. `LoadAPI`, `LoadWorker` et `LoadDatabase` ne parsent que les sections necessaires a leur executable : l'API ne depend donc pas de la cle OpenAI et le worker charge uniquement ses propres paramètres. Le fichier `.env` local reste optionnel et ne remplace jamais une variable deja fournie par le processus ou Railway.

Variables principales :

```env
HTTP_ADDR=:8080
DATABASE_URL=postgresql://course_ai:course_ai_password@localhost:5433/course_ai?sslmode=disable
COGNITO_ISSUER=https://cognito-idp.eu-north-1.amazonaws.com/eu-north-1_EXAMPLE
COGNITO_CLIENT_ID=replace-with-public-app-client-id
LLM_PROVIDER=openai
OPENAI_API_KEY=sk-your-api-key
OPENAI_MODEL=gpt-5.6
OPENAI_MAX_OUTPUT_TOKENS=12000
OPENAI_MAX_RETRIES=0
PROMPTS_DIR=./prompts
GENERATION_WORKER_ENABLED=true
GENERATION_WORKER_CONCURRENCY=1
HTTP_MAX_BODY_BYTES=65536
GENERATION_RATE_LIMIT_REQUESTS=10
GENERATION_MAX_ACTIVE_PER_USER=2
GENERATION_MAX_DAILY_PER_USER=10
GENERATION_MAX_PENDING_JOBS=500
CORS_ALLOWED_ORIGINS=http://localhost:5173
```

Le worker utilise `LLM_PROVIDER=openai` par défaut. Ce mode demande
`OPENAI_API_KEY` et `OPENAI_MODEL`. Les appels du SDK utilisent
`OPENAI_MAX_RETRIES=0` par défaut. Les jobs gèrent la reprise durable.
Les requêtes HTTP sont limitées à 64 Kio et les demandes à 4 000 caractères.
Les limites actives et journalières et la profondeur globale de file sont
vérifiées sous verrou transactionnel PostgreSQL.

### Générer avec Amazon Bedrock

Depuis `backend`, avec PostgreSQL migré et un profil AWS authentifié,
sélectionner un modèle ou un profil d’inférence accessible dans la région
du worker et compatible avec **Converse** et **Structured Outputs**.

```powershell
$env:LLM_PROVIDER = 'bedrock'
$env:BEDROCK_REGION = '<région AWS>'
$env:BEDROCK_MODEL_ID = '<ID ou ARN du modèle ou du profil d’inférence>'
go run ./cmd/worker
```

`BEDROCK_REGION` remplace la région du SDK, qui peut aussi provenir du
profil AWS. En local, `AWS_PROFILE` sélectionne le profil. Sur ECS, le SDK
utilise le rôle de tâche. `BEDROCK_MAX_OUTPUT_TOKENS` vaut `12000` par défaut
et doit respecter le plafond du modèle. La première compilation d’un schéma
peut prendre environ 90 secondes. Garder un délai de job suffisant pour la
compilation et l’inférence. [Configuration IAM et SQS local](docs/api-worker-deployment.md)
· [Sorties structurées Bedrock](https://docs.aws.amazon.com/bedrock/latest/userguide/structured-output.html)

### Générer localement avec le fournisseur mock

Depuis le dossier backend, avec une base de développement migrée, démarrer
le worker avec le fournisseur local.

```powershell
$env:LLM_PROVIDER = 'mock'
go run ./cmd/worker
```

Le scénario « Le terminal Linux en pratique » pose une question de niveau.
Après validation du brief, il génère un module avec deux leçons, un
exercice et un quiz. Le parcours utilise les prompts du projet, le
générateur commun et les jobs durables. Le mode **API** du playground
permet de suivre cette génération après connexion Cognito. Le sélecteur
`LLM_PROVIDER` fonctionne avec les deux transports de file du worker.

## Migrations

Appliquer :

```powershell
make migrate-up
```

Rollback :

```powershell
make migrate-down
```

Statut :

```powershell
make migrate-status
```

La migration `00005_migrate_users_to_clerk.sql` a prepare la transition depuis l'ancienne authentification locale. La migration `00006_add_clerk_ownership_and_webhooks.sql` a introduit l'ownership initial. La migration `00007_remove_clerk_user_sync.sql` retire ensuite la projection `users` et les evenements webhook. La migration `00008_generation_operational_safety.sql` ajoute le suivi de reconciliation des echecs workers et les index d'admission/retention. La migration `00009_generation_history.sql` indexe l'historique chronologique par propriétaire.

La migration `00010_generation_consistency.sql` ajoute la tentative metier des demandes/jobs et la projection de completude du contenu. Elle accompagne une finalisation atomique, la protection des ecritures par tentative et claim, et une reconciliation des contenus complets. Arreter les anciens writers et suivre le [guide de mise en service et de reparation](docs/generation-status-fixes-2026-09-18.md) ; ne pas melanger les anciennes et nouvelles versions de workers. La commande `go run ./cmd/reconcile-generations` est en lecture seule par defaut ; `-apply` demande explicitement une reparation transactionnelle sans appel IA.

## Routes

### Propriétaires des données

La migration `00018_neutral_ownership.sql` renomme les colonnes de
propriété et conserve les valeurs existantes. Appliquer la migration avant
de démarrer ensemble l’API et le worker de cette version. L’adaptateur
Cognito dérive un identifiant opaque du couple issuer/sujet vérifié. Les
anciennes données gardent leur propriétaire historique. Leur transfert
vers un utilisateur Cognito nécessite une correspondance vérifiée et une
réattribution explicite.

### Horloge et authentification

Configurer `COGNITO_ISSUER` et `COGNITO_CLIENT_ID` avec le même client que la SPA. L'API vérifie la signature RS256, le type access, l'émetteur, le client et les dates du jeton, avec une tolérance de 15 secondes. `GET /api/session` confirme l'acceptation du jeton.

Garder l'horloge de l'hote synchronisee (NTP). Un serveur en retard peut rejeter un jeton neuf comme pas encore valide. Sous Windows, `w32tm /query /status` permet de verifier le service de synchronisation ; corriger l'heure via les parametres Windows si le service est arrete. Une modification du middleware necessite le redemarrage de l'API Go.

Sante :

```http
GET /health
GET /health/live
GET /health/ready
```

`/health/live` ne teste que le processus. `/health` et `/health/ready` retournent `503` si PostgreSQL est indisponible ou si le worker attendu est desactive. Toutes les routes `/api` exigent `Authorization: Bearer <access-token>`. Une ressource appartenant a un autre utilisateur est retournee comme introuvable.

Catalogue :

```http
GET    /api/courses
GET    /api/courses/:courseID
DELETE /api/courses/:courseID
GET    /api/courses/:courseID/modules
GET    /api/modules/:moduleID
GET    /api/modules/:moduleID/lessons
GET    /api/lessons/:lessonID
POST   /api/lessons/:lessonID/complete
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
GET  /api/generations/:requestID/jobs
GET  /api/generations/:requestID/result
POST /api/generations/:requestID/retry
DELETE /api/generations/:requestID
GET  /api/generation-jobs/:jobID
```

`POST /api/generations` persiste atomiquement une request, sa session de collecte et un job durable `analysis`. Chaque analyse produit soit un questionnaire de questions ciblees, soit un brief pret a confirmer, soit un resultat hors perimetre.
`POST /api/generations/:requestID/requirements/answers` valide les reponses contre le round et la version courants, les persiste, puis enfile un nouveau job `analysis`. Plusieurs tours sont possibles dans les limites de la policy.
`POST /api/generations/:requestID/requirements/confirm` confirme exactement la version courante du brief et cree le job `architecture` dans la meme transaction.

La collecte est **sans plafond par defaut** : `REQUIREMENTS_LIMITS_ENABLED=false` dans la configuration de l'API. Cela desactive les plafonds de questionnaires, de questions (par formulaire, au total, obligatoires et facultatives), de tours d'analyse et de duree globale. Une question cible un seul champ ; les niveaux utilisent des choix, les disponibilites une duree et les preferences oui/non un booleen. Le texte libre reste possible pour un projet ou un objectif personnel.

Pour retablir les plafonds, definir `REQUIREMENTS_LIMITS_ENABLED=true` et ajuster `REQUIREMENTS_MAX_FORMS`, `REQUIREMENTS_MAX_QUESTIONS_PER_FORM`, `REQUIREMENTS_MAX_QUESTIONS_TOTAL`, `REQUIREMENTS_MAX_REQUIRED_QUESTIONS`, `REQUIREMENTS_MAX_OPTIONAL_QUESTIONS`, `REQUIREMENTS_MAX_ANALYSES` et `REQUIREMENTS_MAX_COLLECTION_TIME` (par exemple `30m`). Voir `.env.example` pour leurs valeurs. Redemarrer l'API apres une modification ; la policy est figee a la creation de chaque demande. Les demandes existantes gardent leurs limites, et une collecte deja terminee n'est pas relancee automatiquement. Les validations de format et de coherence, les limites techniques HTTP/IA, les retries des jobs et les quotas de creation de formations restent distincts.
`POST /api/generations/:requestID/structure` enfile la generation de la formation, des modules et des plans de lessons uniquement a partir d'un brief deja confirme.
`POST /api/generations/:requestID/structure/retry` nettoie atomiquement les donnees partielles et enfile une nouvelle tentative de structure.
`POST /api/generations/lessons/:lessonID/content` enfile la generation et la persistance du contenu d'une lesson.
`POST /api/generations/modules/:moduleID/contents` enfile le contenu manquant des lessons du module.
`GET /api/generations/:requestID/jobs` retourne les etats publics des jobs apres controle du propriétaire de la request. Le frontend peut ainsi reprendre le suivi apres rechargement et suivre les jobs enfants d'un module, sans exposer leurs payloads prives.
`DELETE /api/generations/:requestID` supprime la request, ses jobs et tout son graphe de cours par cascade. Supprimer un cours applique la meme politique. Un worker deja dans un appel OpenAI peut terminer cet appel, mais ses ecritures sont ensuite refusees car son claim a disparu.

La collecte est bornee par le domaine, et pas uniquement par le prompt : trois formulaires, quatre questions par formulaire, dix questions au total, quatre tours d'analyse IA et trente minutes par defaut. Le worker verifie ces limites avant tout appel OpenAI. Une limite atteinte place la session en `exhausted`, termine la request en echec fonctionnel explicite et evite un appel fournisseur inutile.

`GET /api/courses` retourne uniquement des resumes et ne charge pas modules, lessons, contenus et activites. Le graphe complet reste reserve a `GET /api/courses/:courseID`. Les payloads ordinaires de cours/lecon ne contiennent ni corrections d'exercices, ni bonnes reponses de quiz ; la revelation explicite passe par `/api/lessons/:lessonID/solutions`.

`POST /api/lessons/:lessonID/complete` marque une lecon comme terminee de facon idempotente, uniquement si son contenu a deja ete genere (Markdown, exercice ou quiz). Une modification ou une regeneration du contenu remet la lecon a incomplete. Les champs `completed` d'un module et d'une formation sont derives : ils valent `true` seulement lorsque toutes leurs lecons, puis tous leurs modules, sont termines. `CourseResponse.progressPercent` est calcule comme `lecons terminees / toutes les lecons * 100`, avec une division entiere : les lecons sans contenu restent donc dans le denominateur et une formation partiellement generee ne peut pas atteindre 100 %. Cette progression utilisateur est distincte du statut de generation IA du cours.

Toutes les routes longues retournent immediatement `202 Accepted` :

```json
{
  "jobId": "uuid",
  "requestId": "uuid",
  "status": "queued",
  "jobStatus": "queued",
  "statusUrl": "/api/generations/{requestId}/status",
  "jobStatusUrl": "/api/generation-jobs/{jobId}",
  "resultUrl": "/api/generations/{requestId}/result"
}
```

Envoyer un header `Idempotency-Key` sur `POST /api/generations` permet de rejouer la commande sans creer une seconde request. Utiliser `GET /api/generation-jobs/:jobID` pour suivre `queued`, `running`, `retry_scheduled`, `completed`, `failed` ou `cancelled`.

Lorsque `GET /api/generations/:requestID/status` retourne `pipelineStatus: "awaiting_clarification"`, la projection `requirements` contient le brief provisoire, les champs manquants, les hypotheses, les conflits et eventuellement le questionnaire actif. Pour un questionnaire, `actionRequired` vaut :

```json
{
  "actionRequired": {
    "type": "submit_requirements_answers",
    "url": "/api/generations/{requestID}/requirements/answers",
    "requirementsVersion": 4,
    "roundId": "uuid"
  }
}
```

Le frontend affiche `label` et renvoie `value` dans la forme de reponse correspondant au type de question. Exemple :

```json
{
  "roundId": "uuid",
  "requirementsVersion": 4,
  "answers": [
    { "questionId": "current-level", "selectedValues": ["beginner"] },
    { "questionId": "professional-context", "text": "Administrer des serveurs de production" }
  ]
}
```

Lorsque l'analyse retourne un brief complet, `actionRequired.type` vaut `confirm_requirements`. Le client confirme sans renvoyer ou modifier le brief :

```json
{ "requirementsVersion": 6 }
```

Une request de generation n'expose volontairement aucun pourcentage : le nombre de tours IA et de questions varie selon le besoin. `currentStep`, `pipelineStatus`, `requirements.status`, les jobs et `actionRequired` decrivent l'avancement reel.

## Organisation

La carte detaillee des dependances, des flux HTTP/jobs et les regles indiquant ou placer chaque type de code se trouvent dans [`docs/architecture.md`](docs/architecture.md).

```txt
cmd/api                         HTTP, Cognito et services de commandes/lecture
cmd/worker                      execution IA, jobs et serveur de sante prive
docs/architecture.md            guide d'architecture et parcours d'onboarding
internal/config                 chargement .env et variables d'environnement
internal/db                     ouverture du pool PostgreSQL et code sqlc genere
internal/domain                  entités et règles métier pures
internal/application/contract    ports et types applicatifs
internal/application/services    cas d’usage, autorisation et transactions
internal/delivery/http           routeur, handlers, DTO, middleware et OpenAPI
internal/infrastructure/bedrock  adaptateur Amazon Bedrock Converse
internal/infrastructure/cognito  adaptateur Cognito, JWT et clés de signature
internal/infrastructure/clock    horloge système
internal/infrastructure/courseai prompts, schémas, mappings et port LLMProvider
internal/infrastructure/jobs     exécution, baux et maintenance des jobs
internal/infrastructure/mockllm  réponses JSON du scénario local
internal/infrastructure/openai   adaptateur OpenAI
internal/infrastructure/postgres dépôts pgx et unité de travail
internal/infrastructure/prompts  chargement des prompts
internal/shared                  helpers génériques partagés
tests/integration/postgres      tests reels contre PostgreSQL, actives par build tag
tests/testkit                   setup partage reserve aux tests externes
prompts                         fichiers .prompt.md utilises par la generation
migrations                      migrations SQL Goose
```

Les tests unitaires restent a cote du code teste afin de conserver l'acces aux details du package et une navigation directe. Les tests qui exigent PostgreSQL sont isoles dans `tests/integration/postgres` et manipulent uniquement les API exportees. Le package `tests/testkit` centralise seulement le cycle de vie du pool et des transactions de test.

## Commandes utiles

```powershell
make test
make test-race
make test-integration
make test-all
make lint
sqlc vet
govulncheck ./...
go run ./cmd/api
go fmt ./...
```

`make test` n'utilise ni Docker ni PostgreSQL. `make test-integration` attend une base disponible via `DATABASE_URL`, active le build tag `integration`, desactive le cache des resultats et annule automatiquement les transactions de test. Le `DATABASE_URL` local par defaut pointe sur le port `5433` du Docker Compose.

## Pipeline IA

Le flux complet durable est :

1. `POST /api/generations` cree la request et le job `analysis`, puis retourne `202`.
2. Le worker analyse le prompt et la session. Un hors scope termine la request sans cours. Une information importante manquante cree un round et place la request en `awaiting_clarification`.
3. Le frontend soumet les reponses avec `/requirements/answers`. La request repasse a `queued` et un nouveau job `analysis` met a jour le brief, resout les conflits et decide s'il faut un autre round.
4. Quand le brief est complet, le statut demande une confirmation explicite. `/requirements/confirm` fige le `ConfirmedBrief` et enfile `architecture`.
5. Le job `architecture` consomme uniquement ce snapshot confirme, persiste le cours et ses modules, puis cree un job `lesson_plan` par module.
6. Une fois tous les plans persistants, les jobs `lesson_content` generent theorie, exercices et quiz. Le dernier contenu cree le job `finalize_course`.
7. La finalisation marque le cours et la request `completed`.

Aucun job, lease ou worker ne reste reserve pendant l'attente utilisateur. Les routes `/structure` et de contenu restent disponibles pour les generations partielles et les reprises ciblees.

Les reponses HTTP exposent `draftBrief` et `confirmedBrief` avec un DTO `TargetBrief` type et documente dans OpenAPI. Les noms de champs, objets imbriques et tableaux ne dependent donc pas d'une conversion reflective de structures Go, et les tableaux vides sont serialises en `[]`.

## Logs des workers

Le [guide OpenTelemetry](docs/observability.md) décrit le collecteur local,
les trois signaux, les identifiants de corrélation et les réglages ECS.

Le worker pool emet des logs JSON structures sur `stdout`. Chaque execution de job contient les champs de correlation suivants :

- `worker_id`, `job_id`, `generation_request_id` et `parent_job_id` ;
- `job_kind` et `target_id` ;
- `attempt`, `max_attempts` et `priority` ;
- `started_at`, `finished_at` et `duration_ms` ;
- `outcome` et `job_status` ;
- `error`, `error_type` et `error_code` lorsqu'une erreur existe.

Evenements principaux :

```text
generation_worker_started
generation_worker_stopped
generation_job_started
generation_job_completed
generation_job_retry_scheduled
generation_job_failed
generation_job_interrupted
generation_job_claim_lost
generation_job_heartbeat_failed
```

Exemple d'une execution terminee :

```json
{
  "level": "INFO",
  "msg": "generation job completed",
  "event": "generation_job_completed",
  "component": "generation_worker",
  "worker_id": "course-ai-worker:host:1234:0:uuid",
  "job_id": "uuid",
  "generation_request_id": "uuid",
  "parent_job_id": "uuid",
  "job_kind": "lesson_content",
  "target_id": "uuid",
  "attempt": 1,
  "max_attempts": 3,
  "outcome": "success",
  "job_status": "completed",
  "duration_ms": 8421
}
```

Les prompts, payloads et contenus générés restent hors des logs applicatifs. Les réponses OpenAI et Bedrock journalisent le modèle, le prompt logique et les compteurs de tokens fournis par leur SDK, corrélés au job et à la demande. Bedrock ajoute l’identifiant de requête AWS et la raison d’arrêt. L’événement périodique `generation_queue_metrics` expose les volumes par statut, les leases expirées et les échecs à réconcilier.

Le reconciler cherche periodiquement les jobs `failed` dont `failure_handled_at` est nul. Il rejoue de facon idempotente la transition terminale de la request/course, puis marque l'echec comme traite. La retention supprime par lots les jobs terminaux racines et met a `NULL` les sorties brutes IA apres 30 jours par defaut.

Le générateur de cours vit dans `internal/infrastructure/courseai`. Le
worker lui injecte le fournisseur sélectionné et les prompts chargés
depuis `PROMPTS_DIR` par `internal/infrastructure/prompts`.

## Deploiement Railway

Deux services utilisent la racine `backend` et la meme base : `railway.api.json` lance `/app/course-ai-api`, `railway.worker.json` lance `/app/course-ai-worker`. Le Dockerfile construit les deux executables et Goose. Les migrations sont executees uniquement par le pre-deploy de l’API.

Le guide de déploiement couvre les variables par service, la configuration, la bascule et le rollback. Démarrer avec un réplica worker et une concurrence de `1`, puis dimensionner selon les quotas du fournisseur LLM et de PostgreSQL. [Guide de déploiement API et worker](docs/api-worker-deployment.md)

L’API reste disponible sans worker actif ; les jobs attendent dans PostgreSQL. Les deux services ont leurs propres `/health/live` et `/health/ready`. L’API ne charge plus OpenAI ni les prompts. Le worker charge les paramètres de génération et de santé privée.

Configurer dans Railway ou dans le collecteur de logs des alertes sur :

- `/health/ready` en erreur ou indisponible ;
- `generation_queue_metrics.expired_leases > 0` ;
- `generation_queue_metrics.unreconciled_failures > 0` ;
- une profondeur `queued + retry_scheduled + running` proche de `GENERATION_MAX_PENDING_JOBS` ;
- les evenements `generation_job_failed`, `generation_job_claim_failed` et `generation_retention_*_failed` ;
- une hausse du taux de `generation_job_retry_scheduled`, de `duration_ms` ou des tokens OpenAI par `job_kind`.

Avant une promotion publique, exécuter en staging une génération complète avec un utilisateur Cognito et le modèle choisi. Vérifier la pause pour clarification, la reprise, la formation finale, l’ownership, les jobs, les tokens, la durée et le coût. Redémarrer ensuite le service pendant un job pour confirmer sa reprise.

## CI, backup et rollback

Le workflow `.github/workflows/backend-go-ci.yml` regenere sqlc, applique toutes les migrations sur PostgreSQL vide, execute vet, tests unitaires, integration, race detector, `govulncheck`, build Linux et build Docker.

Les scripts `scripts/backup-postgres.sh` et `scripts/restore-postgres.sh` utilisent le format custom de PostgreSQL. Un test de restauration doit etre execute en staging avant la premiere promotion :

```sh
DATABASE_URL="$STAGING_DATABASE_URL" sh scripts/backup-postgres.sh staging.dump
COURSE_AI_CONFIRM_RESTORE=yes DATABASE_URL="$RESTORE_DATABASE_URL" sh scripts/restore-postgres.sh staging.dump
```

Rollback applicatif : redeployer les versions compatibles des deux services ; pour revenir au binaire combine, arreter d’abord le worker separe (voir le guide de bascule). Rollback de schema : sauvegarder d'abord, verifier que la migration est reversible, puis executer `goose down-to <version>` uniquement si l'ancien binaire exige l'ancien schema. Les migrations additives compatibles peuvent rester en place pendant un rollback applicatif.

