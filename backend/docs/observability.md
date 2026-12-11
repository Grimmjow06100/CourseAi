# Observabilité du backend

L’API et le worker initialisent chacun les providers OpenTelemetry pour les
traces, les métriques et les logs. Ils portent respectivement les noms de
service `course-ai-api` et `course-ai-worker`. La ressource indique aussi
l’environnement, la version de déploiement et l’instance du processus.
Les exporteurs utilisent OTLP HTTP/protobuf vers le collecteur configuré.

## Vérifier les trois signaux en local

Depuis la racine, démarrer le collecteur du profil Compose.

```powershell
docker compose --profile telemetry up -d otel-collector
```

Appliquer la migration `00020` depuis `backend` avec `goose up`, puis
ajouter ces valeurs au fichier local `backend/.env` ou aux deux terminaux
qui démarrent l’API et le worker.

```dotenv
TELEMETRY_ENABLED=true
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:4318
OTEL_LOGS_EXPORTER=otlp
OTEL_TRACES_SAMPLER_ARG=1
OTEL_METRIC_EXPORT_INTERVAL=10000
```

Lancer `go run ./cmd/api` puis `go run ./cmd/worker` avec le fournisseur
`LLM_PROVIDER=mock` dans le terminal du worker. Dans le playground, après
connexion Cognito, choisir **API** et démarrer une génération. Depuis la
racine, afficher `docker compose --profile telemetry logs -f otel-collector`.
Chercher l’identifiant `http_request_id` dans le log d’admission ou
`generation_request_id` pour retrouver le job. Les champs `trace_id`
et `span_id` donnent sa position dans le parcours. Le même profil fonctionne
avec [la file SQS émulée](api-worker-deployment.md#exécuter-le-worker-avec-aws-emulator).

La télémétrie est désactivée par défaut. `OTEL_LOGS_EXPORTER=none` conserve
les logs applicatifs JSON sur stdout tout en exportant traces et métriques
si `TELEMETRY_ENABLED=true`. En mode `otlp`, stdout sert aux messages
de bootstrap et aux problèmes du SDK. Le collecteur de développement
affiche les enregistrements filtrés. Il publie son port OTLP sur la
boucle locale de l’hôte.

## Lire un parcours

| Surface | Signaux |
| --- | --- |
| Gin et identité | Spans serveur par route, `http.server.request.duration` ventilée par statut et motif applicatif, requêtes actives, résultat de vérification du jeton et latence JWKS |
| PostgreSQL | Spans d’acquisition, requête nommée et transaction, attente de connexion, durée d’opération, connexions actives/inactives et acquisitions annulées |
| Jobs | Durée depuis l’éligibilité, durée d’exécution, tentatives et workers actifs par type, résultats techniques et dernier succès par opération |
| Outbox et SQS | Publication, réception, acquisition, visibilité et ACK, cas de redelivery et disposition du message, profondeur et âge du backlog PostgreSQL et outbox |
| LLM | Appel fournisseur, validation de la sortie et leurs durées, tokens d’entrée et de sortie lorsque le fournisseur les renvoie |

Un identifiant HTTP correspond à un appel. L’UUID de génération relie la
demande, les jobs et leurs opérations. Un `traceparent` nullable conserve
l’origine de chaque job dans PostgreSQL dès son insertion. Le relais lie
sa publication à cette origine et ajoute le contexte de l’envoi dans un
attribut SQS. Le worker relie ses spans à l’origine et à la livraison.
Une reprise conserve l’origine du job et produit une nouvelle tentative.
Les lignes et les messages plus anciens restent traitables avec un contexte
absent. Le contexte externe valide est un lien du span HTTP, et le serveur
choisit son propre échantillonnage. [Conventions de messagerie OpenTelemetry](https://opentelemetry.io/docs/specs/semconv/messaging/messaging-spans/)

Les dimensions des métriques utilisent des catégories bornées. Les IDs
techniques servent à rechercher des logs et des traces. Les jauges de
`courseai.queue.*` décrivent le même état PostgreSQL vu par les réplicas.
Utiliser une agrégation `max` par environnement, file et état en surveillant
la fraîcheur du relevé. Les compteurs de tentatives décrivent des exécutions.
Les résultats métier durables restent interrogés en PostgreSQL.

Les sorties d’inférence, jetons d’accès, en-têtes HTTP, IP et identifiants
propriétaires restent hors des signaux. Les erreurs des jobs persistent
un code et un résumé expurgé. Les données historiques exigent leur propre
politique de rétention. Les logs et attributs de trace se limitent à des
métadonnées techniques.

## Déployer sur ECS

Utiliser un collecteur OTLP privé, par exemple un sidecar par tâche,
et les identifiants du rôle de tâche pour signer les sorties vers CloudWatch.
Configurer une seule ingestion pour chaque log applicatif, avec des groupes
distincts pour les diagnostics du conteneur et du collecteur. Définir
`APP_VERSION` à partir du déploiement, vérifier les exports par signal et
activer Transaction Search pour l’exploration des traces retenue dans le plan.
[OpenTelemetry vers CloudWatch](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/GettingSetup.html)

Arrêter les anciens binaires avant d’appliquer la migration `00020`.
Leurs requêtes `SELECT *` sur les jobs attendent l’ancienne projection SQL.
Redémarrer ensuite l’API et le worker avec le nouveau binaire. Les sondes
readiness vérifient les relations et colonnes utilisées pour les jobs et
l’outbox. Le débit, l’âge de la file et la santé du collecteur se surveillent
séparément. Les files d’export et l’arrêt du SDK ont un budget borné.
