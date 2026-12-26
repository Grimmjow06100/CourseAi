# Documentation Course AI

## Reprise

1. Lire [AGENTS.md](../AGENTS.md), puis le [bootstrap de contexte](context-bootstrap.md).
2. Depuis la racine, lancer `./scripts/context-report.ps1` et examiner le diff Git.
3. Consulter le [guide backend](../backend/README.md) ou l’[architecture frontend](../frontend/docs/architecture.md).
4. Pour AWS, lire le [guide Terraform](../backend/infrastructure/terraform/README.md). La [baseline](cloud-native-baseline.md) garde l’historique.

## Sources de vérité

| Question | Fichier ou dossier |
| --- | --- |
| Que contient l’API Spring actuelle ? | [POM](../backend/api/pom.xml), [code et configuration](../backend/api/src/main/) et [tests](../backend/api/src/test/) |
| Quel est le contrat HTTP ? | [OpenAPI](../backend/api/src/main/resources/static/openapi.json) |
| Quel est le schéma PostgreSQL ? | [Migrations Flyway](../backend/api/src/main/resources/db/migration/) |
| Comment exécuter le worker ? | [Guide du worker](../backend/workers/README.md) et [lancement local](../backend/README.md#configuration-locale) |
| Quels changements ont été vérifiés ? | [Journal IA](ai-change-log.md), code et résultats de tests du checkout |

Les guides datés documentent l’état du projet au moment de leur rédaction.
Le [guide backend](../backend/README.md) décrit le code en service.

## Maintenance

Mettre à jour le guide propriétaire lors d’un changement de responsabilités,
OpenAPI et ses consommateurs lors d’un changement HTTP, et le
[journal IA](ai-change-log.md) pour chaque lot. Garder les audits comme
références historiques. Les [guides Codex](../.codex/agents/README.md) et
[Claude](../.claude/README.md) décrivent la coordination. Des profils
référencent encore les anciens chemins du module Go. Dans chaque délégation,
utiliser les chemins du checkout et indiquer les `AGENTS.md` applicables.
