# Déploiement séparé de l’API et des workers

Le module Go produit deux exécutables indépendants. PostgreSQL conserve les demandes, les jobs, les baux et l’outbox transactionnelle. Le worker peut recevoir ses jobs depuis SQS ou interroger PostgreSQL en mode de repli.

```mermaid
flowchart LR
    Client --> API[cmd/api : HTTP et Cognito]
    API --> DB[(PostgreSQL : demandes, jobs, contenus et outbox)]
    Worker[cmd/worker : exécution et maintenance] --> DB
    DB --> Relay[Relais outbox du worker]
    Relay --> SQS[File SQS Standard]
    SQS --> Worker
    Worker --> LLM[OpenAI, Amazon Bedrock ou mock]
```

## Exécution locale

Démarrer PostgreSQL depuis la racine du dépôt.

```powershell
docker compose up -d postgres
```

Appliquer les migrations depuis `backend` avec la configuration locale de Goose, puis lancer l’API dans ce même dossier.

```sh
goose up
go run ./cmd/api
```

Pour le mode PostgreSQL, lancer le worker depuis `backend` avec `GENERATION_QUEUE_TRANSPORT=postgres`. C’est le mode par défaut.

```sh
go run ./cmd/worker
```

Un `.env` commun convient au développement. L’API écoute sur `:8080`, le serveur de santé du worker sur `:8081`. Si `PORT` est défini dans le terminal, il s’applique aux deux exécutables : définir alors `HTTP_ADDR` et `WORKER_HEALTH_ADDR` avec des ports distincts.

### Exécuter le worker avec AWS Emulator

Préparer AWS Emulator en HTTPS sur `127.0.0.1:9297`, avec l’authentification locale activée. Le lancement utilise PowerShell 7.3 ou ultérieur et AWS CLI v2. Le script cherche les trois fichiers de l’exécution courante (`config`, `emulator_credentials`, `ca.pem`) dans `.local/.aws/emulator/9297/`, puis dans `~/.aws/emulator/9297/`.

Depuis la racine du dépôt, avec l’API et PostgreSQL en cours d’exécution, lancer le worker SQS dans un terminal dédié.

```powershell
./scripts/start-sqs-worker.ps1
```

Le script confirme le compte d’émulation `000000000000`, crée ou retrouve `course-ai-generation-local` et sa file de lettres mortes, puis passe les paramètres SQS au worker. `-Port`, `-EmulatorDirectory` et `-QueueName` permettent de sélectionner une instance ou une file dédiée. `-SetupOnly` prépare les files et affiche l’URL locale. Le script restaure le profil AWS du terminal avant de démarrer le worker. L’adaptateur SQS charge ses identifiants d’émulation depuis le fichier dédié, ce qui permet au même worker d’utiliser Bedrock avec le profil AWS authentifié.

Pour vérifier le parcours local, se connecter via Cognito, créer une génération dans la SPA ou via l’API, puis suivre le job jusqu’à l’état attendu. Après une interruption du worker, relancer la même commande et suivre la reprise. Un redémarrage de l’émulateur vide ses files et renouvelle ses fichiers de connexion. Relancer le script pour recréer les files. PostgreSQL conserve les jobs et le relais peut republier une livraison restée sans progression.

Le guide officiel décrit le démarrage du conteneur sur Windows et le réglage de sa télémétrie (`EMULATOR_TELEMETRY=off`). [AWS Emulator](https://docs.aws.amazon.com/emulator/latest/userguide/)

## Variables par service

| Service | Configuration |
| --- | --- |
| Les deux | `DATABASE_URL` identique, `APP_ENV=production`, `GENERATION_MAX_PENDING_JOBS` identique (limite partagée à l’admission et lors de la création des jobs suivants), paramètres de pool PostgreSQL et de logs |
| API | `COGNITO_ISSUER`, `COGNITO_CLIENT_ID`, `CORS_ALLOWED_ORIGINS`, paramètres `HTTP_*`, limites d’admission et de fréquence des générations |
| Worker | `LLM_PROVIDER` (`openai` par défaut, `bedrock`, `mock`), `PROMPTS_DIR`, paramètres de workers, leases, reprises, réconciliation, rétention et métriques, `GENERATION_QUEUE_TRANSPORT` |
| Worker avec OpenAI | `OPENAI_API_KEY`, `OPENAI_MODEL`, `OPENAI_MAX_OUTPUT_TOKENS`, `OPENAI_MAX_RETRIES` |
| Worker avec Bedrock | `BEDROCK_MODEL_ID`, `BEDROCK_REGION` si la région du SDK doit être remplacée, `BEDROCK_MAX_OUTPUT_TOKENS` |
| Worker en mode SQS | `GENERATION_SQS_REGION`, `GENERATION_SQS_QUEUE_URL`. En local, le script configure aussi `GENERATION_SQS_ENDPOINT`, `GENERATION_SQS_CA_FILE` et `GENERATION_SQS_CREDENTIALS_FILE` |

Les paramètres détaillés figurent dans [`.env.example`](../.env.example). Le worker charge les paramètres du fournisseur choisi. Pour Bedrock, accorder au rôle de tâche ECS du worker `bedrock:InvokeModel` sur la cible d’inférence et le projet Bedrock utilisés. Pour un profil d’inférence, suivre les permissions du profil et de ses modèles de destination. [API Converse](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_Converse.html) · [Permissions des profils d’inférence](https://docs.aws.amazon.com/bedrock/latest/userguide/inference-profiles-prereq.html)

Le worker exige `GENERATION_WORKER_ENABLED=true`. Pour le suspendre, arrêter son service. Sa concurrence est configurable et vaut `1` par défaut. Dimensionner le nombre de réplicas et la concurrence de chaque worker selon les quotas et le coût du fournisseur LLM. Chaque processus possède son propre pool PostgreSQL. Dimensionner la somme des connexions.

## Docker et Railway

Le Dockerfile produit une image contenant les deux binaires et Goose. La commande par défaut est `/app/course-ai-api` ; le worker utilise `/app/course-ai-worker`. Le conteneur fonctionne sans privilèges root.

Créer deux services Railway depuis le même dépôt et le même commit :

| Réglage | API | Worker |
| --- | --- | --- |
| Root Directory | `backend` | `backend` |
| Config File, chemin depuis la racine du dépôt | `/backend/railway.api.json` | `/backend/railway.worker.json` |
| Start Command | `/app/course-ai-api` | `/app/course-ai-worker` |
| Pre-deploy | `sh /app/scripts/migrate.sh` | Aucun |
| Healthcheck | `/health/ready` | `/health/ready` |
| Domaine public | API utilisée par le frontend | Aucun nécessaire |

Les fichiers JSON versionnent ces commandes, les healthchecks et la politique de redémarrage. Chaque service écoute sur son `PORT` Railway si l’adresse explicite correspondante n’est pas renseignée. Ne pas recopier les adresses locales dans Railway. Seul le déploiement API applique les migrations ; ne pas lancer de migration concurrente depuis le worker. Pour une évolution de schéma, déployer des migrations additives compatibles avant le code qui en dépend et coordonner les versions.

La création des services, le choix du fichier de configuration, leurs variables et le déploiement effectif restent des opérations Railway. Références : [configuration versionnée](https://docs.railway.com/config-as-code/reference), [commandes de démarrage](https://docs.railway.com/builds/build-and-start-commands), [pre-deploy](https://docs.railway.com/deployments/pre-deploy-command).

## Santé et comportement en panne

Le [guide OpenTelemetry](observability.md) décrit la migration `00020`,
le profil local de collecte et la configuration du collecteur sur ECS.

- API : `/health/live` indique que HTTP répond ; `/health/ready` vérifie PostgreSQL. L’absence de worker ne met pas l’API en panne.
- Worker : seuls `/health/live` et `/health/ready` sont exposés. La disponibilité vérifie PostgreSQL et l’absence d’arrêt en cours, sans appeler OpenAI.
- Un healthcheck vert ne prouve pas que les jobs avancent. Surveiller les métriques de file, les heartbeats, les leases expirés, les échecs non réconciliés et le temps d’attente des jobs.
- Une panne de publication SQS laisse les écritures validées dans PostgreSQL. Surveiller l’âge des intentions en attente, les erreurs de publication, l’âge des messages et la file de lettres mortes en plus des sondes.
- Si les workers sont arrêtés, les demandes restent en file dans la limite d’admission. Les lectures et le suivi restent disponibles via l’API.
- En arrêt normal, le worker annule son traitement avec le mécanisme existant de nettoyage et de reprise. Après un arrêt brutal, les leases expirent et les jobs sont récupérés. Les protections de claim et de tentative empêchent les écritures obsolètes, mais un appel IA interrompu peut être refait et facturé une seconde fois : il ne s’agit pas d’une exécution exactement une fois.

## Première bascule vers SQS et retour arrière

1. Sauvegarder la base et exécuter la migration outbox avec la tâche Goose dédiée. Déployer les binaires compatibles en mode `postgres` pendant la préparation de la file.
2. Créer une file SQS Standard et sa DLQ dans l’environnement cible. Sur ECS, donner au rôle de tâche du worker `sqs:SendMessage`, `sqs:ReceiveMessage`, `sqs:DeleteMessage` et `sqs:ChangeMessageVisibility` sur la file. Le rôle API reste centré sur ses propres accès. [Permissions SQS](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-api-permissions-reference.html)
3. Arrêter les anciens workers et laisser expirer les baux encore actifs si leur exécution a été interrompue. Démarrer les workers compatibles avec `GENERATION_QUEUE_TRANSPORT=sqs`, la région et l’URL de la file. Le rôle de tâche fournit les identifiants AWS en production. Réserver les réglages d’endpoint, de CA et d’identifiants explicites à l’émulateur.
4. En staging, vérifier le rattrapage des jobs déjà en attente, une génération complète, une relance et la reprise après arrêt d’un worker. Contrôler le backlog de l’outbox, les erreurs d’acquisition et la DLQ pendant le test.
5. Pour revenir au dépilement PostgreSQL, arrêter les workers SQS puis relancer les mêmes binaires avec `GENERATION_QUEUE_TRANSPORT=postgres`. Garder la migration additive en place. Lors d’une reprise du mode SQS, vérifier le rattrapage et les messages devenus obsolètes. Après une restauration de PostgreSQL à une date antérieure, basculer vers une file neuve pour isoler les anciennes livraisons.

Les tests d’intégration utilisent deux pools indépendants : une API sans IA enfile un job, son pool est fermé, un worker exécute l’analyse, puis une API recréée lit le résultat et applique toujours les contrôles d’accès.
