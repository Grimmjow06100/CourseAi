# Bootstrap de contexte Course AI

1. Lire [AGENTS.md](../AGENTS.md) et les consignes du composant concerné.
2. Exécuter `./scripts/context-report.ps1` et examiner le diff de travail.
3. Lire le [guide backend](../backend/README.md) pour le démarrage local
   et le [journal IA](ai-change-log.md) pour le dernier lot.

## Parcours

La SPA React appelle Spring Boot pour la session Cognito, les commandes
de génération, le catalogue et la progression. Spring crée et conserve
la demande, présente les questions, exige une confirmation de la version
du brief et orchestre les opérations. PostgreSQL conserve les états,
jobs, outbox et résultats reçus. Le worker Go consomme les commandes
SQS et renvoie ses calculs sur la file de résultats. Les contenus
et l’état métier sont enregistrés par Spring.

## Points d’entrée

| Lot | Point d’entrée |
| --- | --- |
| Routes REST et contrat | [API Spring](../backend/api/src/main/java/com/courseai/api/), [OpenAPI](../backend/api/src/main/resources/static/openapi.json) |
| Génération, questionnaire, SQS | [Services Spring](../backend/api/src/main/java/com/courseai/api/generation/), [worker](../backend/workers/) |
| PostgreSQL | [Flyway](../backend/api/src/main/resources/db/migration/) |
| React et atelier de composants | [Frontend](../frontend/README.md) |
| Topologie et OTLP | [Backend](../backend/README.md), [baseline AWS historique](cloud-native-baseline.md) |

## Invariants

- Vérifier l’ownership avant toute lecture ou modification.
- Créer le job et son outbox dans la transaction métier.
- Fonder l’architecture sur un brief confirmé à une version précise.
- Acquitter SQS après la persistance du résultat ou l’identification
  d’une livraison dépassée. Vérifier la demande, le job et le numéro de
  livraison pour protéger le résultat courant.
- Garder les appels LLM hors des transactions et les jetons et contenus
  privés hors des signaux de télémétrie.
