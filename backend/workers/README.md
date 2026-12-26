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
| `internal/domain/brief/` | Brief de l’apprenant : champs, vocabulaires fermés et règles de complétude. |
| `internal/domain/requirements/` | Questionnaire unique : questions, dépendances, bornes, réponses et décision. |
| `internal/domain/course/` | Cours produit : modules, leçons, quiz, catalogue MDX, normalisation et validation. |
| `internal/domain/job/` | Calculs acceptés par le worker. |
| `internal/contract/` | Entrées, sorties et interface du générateur. |
| `internal/infrastructure/sqs/` | Réception (`result_worker.go`), format des messages (`messages.go`) et visibilité (`visibility.go`). |
| `internal/infrastructure/courseai/` | Générateur, schémas (`schemas.go`), contrôle des sorties et mesures MDX. |
| `internal/infrastructure/openai/` | Adaptateur `LLMProvider` câblé par `cmd/worker`. |
| `internal/infrastructure/mockllm/` | Fournisseur de recette hors ligne, à câbler à la place d’OpenAI dans `newLLMProvider`. |
| `prompts/` | Un prompt par étape de calcul. |

`requirements` et `course` peuvent importer `brief`, jamais l’inverse. Un
test d’architecture vérifie ces dépendances. Les identités, les statuts et
leurs transitions appartiennent à l’API : le domaine du worker n’en garde
que ce que ses calculs lisent.

Le [guide backend](../README.md) décrit l’exécution locale avec les deux
files et l’émulateur SQS.

```powershell
go test ./...
```

Le worker n’ouvre aucune connexion PostgreSQL et ne dépend d’aucun pilote
de base de données. La persistance, le schéma Flyway et l’outbox
appartiennent à l’API Spring.
