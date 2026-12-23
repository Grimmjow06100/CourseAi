# Backend Course AI

L’API Spring Boot contrôle l’identité, le catalogue, la progression, la
génération et PostgreSQL. Le worker Go exécute les appels LLM avec OpenAI.
Spring lui transmet les données utiles
dans une file SQS. Le worker publie un résultat dans une deuxième file.

## Structure

| Composant | Responsabilité |
| --- | --- |
| [API Java 25](api/) | Contrôleurs MVC, services métier, repositories PostgreSQL, Cognito, outbox et consommateur de résultats. |
| [Worker Go](workers/) | Calcul du questionnaire, de l’architecture, des plans de leçons et de leur contenu. |
| [Contrat HTTP](api/src/main/resources/static/openapi.json) | Source de la documentation et des types React. |
| [Flyway](api/src/main/resources/db/migration/) | Historique des migrations PostgreSQL et propriété du schéma. |
| [Infrastructure locale](infrastructure/) | Variables PostgreSQL du Compose, scripts de sauvegarde et collecte OTLP locale. |

Le résultat SQS contient l’identifiant du job et son numéro de livraison.
Spring verrouille la demande dans PostgreSQL, vérifie que le job appartient
toujours à sa tentative courante et inscrit le résultat dans l’inbox.
État métier, contenu, inbox et nouveaux jobs/outbox sont persistés dans
la même transaction. Le consommateur acquitte le message SQS après le
commit. Les SQS Standard peuvent redélivrer les messages, y compris les
commandes de calcul. Une redélivrance de résultat ne duplique pas les
écritures. Les files de commandes et résultats ont chacune leur DLQ.

Une erreur ne touche que le job concerné :

- Un job impossible à publier est mis en échec (`invalid_command`). Si la
  panne peut passer (base ou SQS indisponible), il est réessayé plus tard,
  sans consommer de tentative tant que sa commande n’est pas partie.
- Un résultat inexploitable met fin à la tentative (`invalid_result`) et le
  job est relancé tout de suite, dans la limite de ses trois tentatives.
- Seul un message qui n’identifie aucun job, ou un résultat que l’API n’a pas
  pu enregistrer malgré les relivraisons, finit en DLQ.

L’API n’envoie que `GENERATION_MAX_IN_FLIGHT` commandes à la fois (20 par
défaut). Les autres attendent dans PostgreSQL, où aucun délai ne court. Régler
cette limite près de `GENERATION_WORKER_CONCURRENCY` multiplié par le nombre de
workers. Trop haute, les commandes expirent dans la file. Trop basse, des
workers restent inactifs.

Le format de message courant porte `version: 2`, `jobId`, `requestId`,
`kind` et `dispatchSeq`. La commande ajoute `input` et `expiresAt`, la
fin du délai de résultat : le worker jette une commande périmée et ne calcule
pas au-delà. Le résultat reprend
ces valeurs et ajoute `status` avec `output` en cas de succès, ou
`errorCode` et `retryable` en cas d’échec. Spring conserve les identifiants
de ses ressources et applique les transitions après vérification de
l’enveloppe. Les étapes locales de coordination restent dans Spring.

Tout le JSON utilise les noms lowerCamelCase du contrat OpenAPI : réponses
HTTP, commandes et résultats SQS, documents `jsonb` en base. Les sigles
s’écrivent comme des mots (`requestId`, `referenceUrl`). Les types Go échangés
déclarent ces noms par un tag `json`, et l’API les lit sans conversion. Les
tables et colonnes SQL restent en snake_case. Des tests Go et Java vérifient
ces noms des deux côtés. L’API et le worker se déploient ensemble quand un nom
change. Le worker refuse une
analyse dont le brouillon ne respecte pas les règles du domaine. Il refuse
aussi un brief proposé à la confirmation s’il est incomplet, puis une
architecture sans brief confirmé et complet. Spring possède `version`,
`confirmedAt` et `resolution` : il numérote les brouillons, construit
`resolution.evidence` à partir des propositions de l’analyse et fige
hypothèses, conflits et confirmation à la validation. Les vocabulaires
fermés et les chemins de champ viennent de
`workers/internal/domain/brief_vocabulary.go`. Un test Go les compare au
contrat OpenAPI.

## Configuration locale

Copier les `.env.example` dans `api/`, `workers/` et `infrastructure/`
pour préparer les paramètres locaux. Le profil `dev` importe `api/.env`
après activation. Le Compose part du répertoire `backend/api/` et utilise
`../infrastructure/.env` pour PostgreSQL. Pour la connexion frontend,
renseigner l’issuer Cognito, l’identifiant public du client et les origines
CORS autorisées.

Démarrer l’émulateur AWS local, puis utiliser deux terminaux à la racine.
Le lanceur prépare deux files et leurs DLQ et passe le certificat local
aux clients SQS. Le worker lit `OPENAI_API_KEY` et `OPENAI_MODEL` dans
`backend/workers/.env`.

```powershell
# Terminal API
./scripts/start-sqs-worker.ps1 -Service api

# Terminal worker
./scripts/start-sqs-worker.ps1 -Service worker
```

Démarrer ensuite le frontend en suivant son [guide](../frontend/README.md).
Le fournisseur LLM est câblé dans `newLLMProvider`
(`workers/cmd/worker/app.go`). Pour travailler sans appel OpenAI, y renvoyer
`mockllm.Provider{}` : il génère un parcours Linux qui passe par une
question, la confirmation du brief et le contenu du cours. Les deux
processus peuvent s’exécuter avec `-QueueName` identique pour isoler un
autre environnement local.

| Profil Spring | Comportement |
| --- | --- |
| `dev` | Importe le dotenv, démarre Compose, applique Flyway et expose Swagger. |
| `test` | Applique Flyway sur PostgreSQL isolé, identité fictive, exports OTLP désactivés. |
| `prod` | Lit la configuration du processus, expose les sondes et utilise le rôle IAM du service pour SQS. L’exécution Flyway est activée explicitement au déploiement. |

## PostgreSQL et déploiement

Fournir `DB_URL` au format JDBC, `DB_USERNAME`, `DB_PASSWORD`,
`COGNITO_ISSUER`, `COGNITO_CLIENT_ID`, `CORS_ALLOWED_ORIGINS`, les deux URL
SQS et la région. La configuration du worker précise les deux files et
son fournisseur LLM ; il ne reçoit aucune variable de base de données. Les variables locales de certificat et d’identifiants
SQS ne sont utiles qu’avec l’émulateur HTTPS sur loopback.

Utiliser une base vide pour une première installation. Pour reprendre
une base initialisée avec les migrations Go, comparer le schéma à la
version Flyway correspondante sur une restauration isolée, puis
enregistrer explicitement cette version dans l’historique Flyway. Une
base à jour avant ce portage correspond à la version 20. L’activation
automatique d’une baseline reste désactivée. Planifier le drainage des
anciens jobs et des messages au format précédent avant le changement
de files. Les anciennes commandes ne contiennent pas le contexte de calcul.

La migration V023 construit ses index avec `CONCURRENTLY` : Flyway
l’exécute hors transaction et utilise un verrou de session
(`spring.flyway.postgresql.transactional-lock=false`). Si elle échoue,
supprimer l’index `INVALID` restant avant de relancer. V025 supprime
des colonnes inutilisées et leurs données. V026 reconstruit
`course_generation_status` avec les seuls statuts écrits par l’API
(`lessons_generating`, `content_generating`, `completed`, `failed`,
`partial`) ; les cours restés sur un ancien statut passent à l’étape
courante la plus proche.

L’API purge elle-même l’historique de génération, toutes les heures et
par lots : événements publics (90 jours), outbox publiée (7 jours), inbox
des résultats (30 jours), commandes de reprise (7 jours) et budgets de
limitation (1 jour). Les variables `GENERATION_RETENTION_*` ajustent ces
durées et `GENERATION_RETENTION_ENABLED=false` coupe la purge. Une
demande dont des événements ont été purgés passe `historyComplete` à
`false`.

En production, prévoir les politiques IAM minimales pour chaque sens et
reprendre les réglages de files du lanceur local :

| File | `maxReceiveCount` | Rétention |
| --- | --- | --- |
| Commandes | 5 | 4 jours |
| Résultats | 20 (environ 20 minutes de panne) | 4 jours |
| DLQ de chaque file | sans objet | 14 jours |

Poser une alarme CloudWatch sur `ApproximateNumberOfMessagesVisible` > 0 pour
chaque DLQ. Le compteur `courseai.generation.results` de l’API distingue les
résultats `applied`, `duplicate`, `stale`, `rejected` et `pending` (non traités,
SQS les relivrera). En local, `-Service dlq` affiche le nombre de messages :

```powershell
./scripts/start-sqs-worker.ps1 -Service dlq
```

Lire un message de la DLQ et corriger la cause avant de le rejouer avec
`aws sqs start-message-move-task --source-arn <ARN de la DLQ>`. Le rejeu est
sans danger : un résultat dont la tentative est terminée est ignoré, une
commande périmée est jetée.

Garder `SQS_RESULT_TIMEOUT_SECONDS` supérieur à la durée du calcul Go
`GENERATION_JOB_DEFAULT_TIMEOUT` et au délai d’attente visé dans la file.

## Vérification

```powershell
Set-Location backend/api
.\mvnw.cmd test
Set-Location ../workers
go test ./...
```

La CI GitHub reste à déclenchement manuel. Pour le diagnostic local,
les profils Compose `telemetry` et `lgtm` démarrent les collecteurs.
Les messages SQS transportent la corrélation W3C via `traceparent`.
Les logs de l'API sortent sur la console avec le `request_id` et partent
aussi au collecteur OTLP (appender Logback OpenTelemetry, attribut
`request_id`) quand `OTLP_LOGS_ENABLED` est vrai, ce qui est le défaut.
