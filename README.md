# Course AI

Course AI génère des formations informatiques à partir d’une demande, d’un
questionnaire de spécification si nécessaire et d’un brief confirmé. La
génération s’exécute en arrière-plan.

## Reprendre le projet

1. Lire [AGENTS.md](AGENTS.md) et le [bootstrap de contexte](docs/context-bootstrap.md).
2. Depuis la racine, lancer `./scripts/context-report.ps1` et examiner le diff Git.
3. Ouvrir le [guide backend](backend/README.md) ou le [guide frontend](frontend/README.md)
   selon le parcours à reprendre.

## Composants

| Dossier | Responsabilité |
| --- | --- |
| [backend/api/](backend/api/) | API Spring Boot, Cognito, PostgreSQL, Flyway, outbox et résultats SQS. |
| [backend/workers/](backend/workers/) | Worker de calcul Go, adaptateurs LLM et transport SQS. |
| [backend/infrastructure/](backend/infrastructure/) | Configuration locale PostgreSQL, collecte OTLP et [Terraform AWS](backend/infrastructure/terraform/README.md). |
| [frontend/](frontend/) | SPA React et atelier de composants raccordés au contrat de l’API. |

Spring enregistre les données et les jobs dans PostgreSQL. Le worker Go
reçoit ses commandes via SQS et renvoie ses résultats dans une file dédiée.
[Architecture et commandes backend](backend/README.md)

## Documentation

- [Index](docs/README.md) pour les sources de vérité et les guides.
- [Baseline cloud](docs/cloud-native-baseline.md) pour l’historique de préparation AWS.
- [Journal des changements IA](docs/ai-change-log.md) pour les lots et leurs vérifications.
- [Historique de la refonte du site](docs/site-refactor-progress.md) et [dossier historique de livraison](docs/site-refactor-release.md).
