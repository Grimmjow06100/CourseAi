# Déploiement séparé de l’API et des workers

Le module Go produit deux exécutables indépendants. Ils utilisent la même base PostgreSQL et la file durable existante : aucune migration supplémentaire ni nouveau broker n’est nécessaire pour cette séparation.

```mermaid
flowchart LR
    Client --> API[cmd/api : HTTP et Clerk]
    API --> DB[(PostgreSQL : demandes, jobs, contenus)]
    Worker[cmd/worker : exécution et maintenance] --> DB
    Worker --> OpenAI
```

## Exécution locale

Après les migrations, lancer depuis `backend-go` dans deux terminaux :

```sh
go run ./cmd/api
```

```sh
go run ./cmd/worker
```

Un `.env` commun convient au développement. L’API écoute sur `:8080`, le serveur de santé du worker sur `:8081`. Si `PORT` est défini dans le terminal, il s’applique aux deux exécutables : définir alors `HTTP_ADDR` et `WORKER_HEALTH_ADDR` avec des ports distincts.

## Variables par service

| Service | Configuration |
| --- | --- |
| Les deux | `DATABASE_URL` identique, `APP_ENV=production`, `GENERATION_MAX_PENDING_JOBS` identique (limite partagée à l’admission et lors de la création des jobs suivants), paramètres de pool PostgreSQL et de logs |
| API | `CLERK_SECRET_KEY`, `CLERK_AUTHORIZED_PARTIES`, `CORS_ALLOWED_ORIGINS`, paramètres `HTTP_*`, limites d’admission et de fréquence des générations |
| Worker | `OPENAI_API_KEY`, `OPENAI_MODEL`, `OPENAI_MAX_OUTPUT_TOKENS`, `OPENAI_MAX_RETRIES`, `PROMPTS_DIR`, paramètres de workers, leases, retries, réconciliation, rétention et métriques |

Voir [`.env.example`](../.env.example) pour les noms et valeurs détaillés. L’API ne lit plus les paramètres OpenAI ou workers. Le worker ne nécessite ni Clerk ni CORS. Conserver les secrets de chaque rôle dans son service.

Le worker refuse `GENERATION_WORKER_ENABLED=false` : pour le suspendre, arrêter son service. Sa concurrence est configurable en production, avec une valeur initiale de `1`. Le nombre total d’appels simultanés dépend du nombre de réplicas multiplié par la concurrence de chaque worker ; tenir compte des quotas et du coût OpenAI. Chaque processus possède son propre pool PostgreSQL : dimensionner la somme des connexions.

## Docker et Railway

Le Dockerfile produit une image contenant les deux binaires et Goose. La commande par défaut est `/app/course-ai-api` ; le worker utilise `/app/course-ai-worker`. Le conteneur fonctionne sans privilèges root.

Créer deux services Railway depuis le même dépôt et le même commit :

| Réglage | API | Worker |
| --- | --- | --- |
| Root Directory | `backend-go` | `backend-go` |
| Config File, chemin depuis la racine du dépôt | `/backend-go/railway.api.json` | `/backend-go/railway.worker.json` |
| Start Command | `/app/course-ai-api` | `/app/course-ai-worker` |
| Pre-deploy | `sh /app/scripts/migrate.sh` | Aucun |
| Healthcheck | `/health/ready` | `/health/ready` |
| Domaine public | API utilisée par le frontend | Aucun nécessaire |

Les fichiers JSON versionnent ces commandes, les healthchecks et la politique de redémarrage. Chaque service écoute sur son `PORT` Railway si l’adresse explicite correspondante n’est pas renseignée. Ne pas recopier les adresses locales dans Railway. Seul le déploiement API applique les migrations ; ne pas lancer de migration concurrente depuis le worker. Pour une évolution de schéma, déployer des migrations additives compatibles avant le code qui en dépend et coordonner les versions.

La création des services, le choix du fichier de configuration, leurs variables et le déploiement effectif restent des opérations Railway. Références : [configuration versionnée](https://docs.railway.com/config-as-code/reference), [commandes de démarrage](https://docs.railway.com/builds/build-and-start-commands), [pre-deploy](https://docs.railway.com/deployments/pre-deploy-command).

## Santé et comportement en panne

- API : `/health/live` indique que HTTP répond ; `/health/ready` vérifie PostgreSQL. L’absence de worker ne met pas l’API en panne.
- Worker : seuls `/health/live` et `/health/ready` sont exposés. La disponibilité vérifie PostgreSQL et l’absence d’arrêt en cours, sans appeler OpenAI.
- Un healthcheck vert ne prouve pas que les jobs avancent. Surveiller les métriques de file, les heartbeats, les leases expirés, les échecs non réconciliés et le temps d’attente des jobs.
- Si les workers sont arrêtés, les demandes restent en file dans la limite d’admission. Les lectures et le suivi restent disponibles via l’API.
- En arrêt normal, le worker annule son traitement avec le mécanisme existant de nettoyage et de reprise. Après un arrêt brutal, les leases expirent et les jobs sont récupérés. Les protections de claim et de tentative empêchent les écritures obsolètes, mais un appel IA interrompu peut être refait et facturé une seconde fois : il ne s’agit pas d’une exécution exactement une fois.

## Première bascule et retour arrière

1. Préparer le service worker et ses variables sans le démarrer ; sauvegarder les données selon la procédure habituelle.
2. Déployer la nouvelle API et laisser l’ancien processus combiné s’arrêter. Les nouveaux jobs peuvent temporairement rester en file.
3. Démarrer le service worker avec le même commit et la même base. Vérifier ses healthchecks, sa consommation des jobs et l’absence d’erreurs de claims.
4. En staging, vérifier avec Clerk et OpenAI une génération complète, les clarifications, une relance, puis un redémarrage API pendant un job. Redémarrer séparément le worker et vérifier la reprise.
5. Pour revenir à l’ancien binaire combiné, arrêter d’abord le nouveau service worker afin de ne pas doubler involontairement la concurrence. Cette séparation ne modifie pas le schéma.

Les tests d’intégration utilisent deux pools indépendants : une API sans IA enfile un job, son pool est fermé, un worker exécute l’analyse, puis une API recréée lit le résultat et applique toujours les contrôles d’accès.
