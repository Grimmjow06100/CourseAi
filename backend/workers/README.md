# Worker de génération Go

Le binaire `cmd/worker` consomme les commandes versionnées de Spring dans
une file SQS. Il appelle OpenAI, puis
publie le résultat ou l’échec sur une file distincte. Il acquitte la
commande après acceptation du résultat par SQS, qu’il réessaie pendant
`GENERATION_JOB_PUBLISH_TIMEOUT` (2 min par défaut). Il jette une commande
dont `expiresAt` est passé. Spring valide la tentative
et enregistre le résultat dans PostgreSQL.

| Emplacement | Responsabilité |
| --- | --- |
| `cmd/worker/` | Démarrage, câblage du fournisseur LLM, configuration, télémétrie et sondes. |
| `internal/infrastructure/sqs/result_worker.go` | Réception, visibilité et publication des résultats. |
| `internal/infrastructure/courseai/` | Générateur et préparation des appels LLM. |
| `internal/infrastructure/openai/` | Adaptateur `LLMProvider` câblé par `cmd/worker`. |
| `internal/infrastructure/mockllm/` | Fournisseur de recette hors ligne, à câbler à la place d’OpenAI dans `newLLMProvider`. |
| `prompts/` | Prompts du worker. |

Le [guide backend](../README.md) décrit l’exécution locale avec les deux
files et l’émulateur SQS.

```powershell
go test ./...
```

Le worker n’ouvre aucune connexion PostgreSQL et ne dépend d’aucun pilote
de base de données. La persistance, le schéma Flyway et l’outbox
appartiennent à l’API Spring.
