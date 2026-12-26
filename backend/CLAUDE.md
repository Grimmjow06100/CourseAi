# Consignes du backend Course AI

Lire le [guide backend](README.md) et le [bootstrap](../docs/context-bootstrap.md).

- L’API Spring dans `api/` porte le métier, l’API REST, la persistance et
  Flyway. Organiser par fonctionnalité et conserver les responsabilités du
  contrôleur, du service et du repository.
- Respecter le [contrat OpenAPI](api/src/main/resources/static/openapi.json),
  l’ownership Cognito et la stabilité de l’identifiant propriétaire.
- Verrouiller la demande avant les jobs. Préserver les versions du
  questionnaire, l’idempotence, l’outbox et le traitement des résultats.
- Ne jamais renvoyer la correction d’un quiz avant une tentative. Garder le
  score, les verrous et la progression dans l’API.
- Une version activée du catalogue MDX est immuable. Pour la changer, ajouter
  une version et mettre à jour le corpus partagé avec le frontend.
- Le [worker Go](workers/) reçoit les commandes SQS, calcule et publie des
  résultats. Garder les appels LLM et leur observation dans le worker.
- Ajouter les migrations PostgreSQL dans
  `api/src/main/resources/db/migration/`. Garder les versions appliquées
  immuables et la reprise de bases existantes explicite.
- Lancer les tests Java avec le Maven Wrapper et Java 25, les tests Go
  depuis `workers/` et les vérifications frontend après une modification
  du contrat. Consigner ce qui a été exécuté dans le [journal IA](../docs/ai-change-log.md).
