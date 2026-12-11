# Course AI Backend - Engineering Instructions

Ce fichier complete les instructions de `../AGENTS.md` pour tout travail realise dans `backend`.
Les regles les plus specifiques a ce dossier priment sur les regles generales lorsque cela est necessaire.

Lire la [carte des packages](docs/architecture.md) pour les flux de requêtes et
de génération. Le module Go déclare la version minimum de la chaîne d'outils.

## Objectif du backend

Course AI genere des formations IT structurees au moyen d'une pipeline IA asynchrone.
Le backend doit rester lisible par un nouveau developpeur, testable sans fournisseur externe et robuste face aux reprises,
aux redemarrages et aux reponses invalides du modele.

Priorites d'implementation :

1. correction metier et coherence des donnees ;
2. securite, autorisation et isolation des utilisateurs ;
3. fiabilite des jobs et de la persistence ;
4. lisibilite et testabilite ;
5. performance mesuree, sans abstraction speculative.

## Architecture obligatoire

La direction des dependances est :

```text
cmd/api -> delivery/http, application/services, infrastructure
cmd/worker -> application/services, infrastructure
delivery/http, infrastructure, application/services -> application/contract -> domain
application/services -> domain
```

En pratique :

| Package | Responsabilite | Interdictions |
| --- | --- | --- |
| `internal/domain` | Entites, value objects, invariants, validations et transitions metier | SQL, HTTP, Gin, pgx, sqlc, OpenAI, environnement |
| `internal/application/contract` | Ports, interfaces consommatrices, erreurs applicatives et types de cas d'usage | Implementations concretes, orchestration metier |
| `internal/application/services` | Cas d'usage, autorisation, orchestration, transactions et politique de generation | Gin, lignes sqlc, types des SDK d’inférence |
| `internal/delivery/http` | Router, middleware, DTO, mapping HTTP et OpenAPI | Accès SQL direct, appels aux modèles, workflow métier |
| `internal/infrastructure/postgres` | Repositories, mappers, UnitOfWork et sqlc | Decisions de workflow, autorisation HTTP |
| `internal/infrastructure/cognito` | Vérification des jetons et résolution du principal applicatif | Routes HTTP et décisions d’autorisation métier |
| `internal/infrastructure/courseai` | Préparation des prompts et schémas, mapping des réponses et port technique `LLMProvider` | SDK fournisseur, persistance, HTTP |
| `internal/infrastructure/openai` | Appels Responses API, extraction JSON, métriques d’usage et erreurs OpenAI | Persistance, handlers et logique métier de génération |
| `internal/infrastructure/bedrock` | Appels Converse, adaptation des schémas, métriques d’usage et erreurs Bedrock | Persistance, handlers et logique métier de génération |
| `internal/infrastructure/mockllm` | Réponses JSON déterministes pour le scénario local | Accès réseau et stockage d’état |
| `internal/infrastructure/jobs` | Worker pool, claims, leases, heartbeat, retry et maintenance generique | Decisions de generation de cours |
| `internal/infrastructure/observability` | SDK OpenTelemetry, export OTLP, corrélation et filtrage des logs | Règles métier, choix des politiques de reprise |
| `internal/infrastructure/prompts` | Chargement des fichiers `.prompt.md` | Interpretation metier des prompts |
| `internal/shared` | Helpers generiques reutilises par plusieurs packages | Regles metier ou helpers propres a un seul adaptateur |
| `internal/db/sqlc` | Code genere par sqlc | Toute modification manuelle |
| `cmd/api` | Composition de l'API, configuration HTTP et cycle de vie API | Construction OpenAI, execution worker, regles metier |
| `cmd/worker` | Composition du worker, configuration IA et cycle de vie worker | Fournisseur d’identité, routes publiques, regles metier |

Le domaine ne doit jamais importer une couche plus externe. Une violation de cette regle doit etre corrigee par inversion de dependance,
pas par un cast, un import indirect ou une interface placee dans un package technique.

- Garder un point de composition par exécutable. Organiser les méthodes de
  génération par cas d'usage, exécution, planification, persistance, suivi ou validation.
- `tests/architecture` vérifie la direction des dépendances. Toute exception
  à sa liste d'autorisations exige une décision d'architecture documentée.

## Clean Code

- Donner a chaque fonction, type et package une responsabilite identifiable.
- Utiliser des noms qui decrivent l'intention metier : `ConfirmQuestionnaire`, `ClaimJob`, `ReplaceLessonContent` sont preferables a `Process` ou `Handle`.
- Preferer un flux de controle explicite aux conditions imbriquees, aux callbacks opaques et aux fonctions qui font plusieurs operations metier.
- Garder les transformations pures separees des effets de bord.
- Valider les entrees a la frontiere, puis maintenir les invariants dans le domaine.
- Eviter les abstractions generiques sans besoin reel : pas de repository universel, pas de wrapper pass-through, pas d'interface pour chaque helper.
- Definir les interfaces au niveau du consommateur. Une implementation ajoute une assertion de compilation dans son package d'infrastructure.
- Ne pas dupliquer une regle entre handler, service, domaine et frontend. La decision metier appartient au domaine ou au service selon sa nature.
- Retourner rapidement sur erreur avec des messages contextuels.
- Wrapper les erreurs avec `%w`; utiliser `errors.Is` et `errors.As` pour les decisions.
- Ne pas utiliser `panic` pour une erreur recuperable, une entree invalide ou un echec fournisseur.
- Ajouter un commentaire GoDoc aux API exportees dont le cycle de vie, les limites ou les effets ne sont pas evidents.
- Ajouter des commentaires uniquement pour expliquer une decision ou un invariant non evident.
- Ne pas introduire de changement de formatage ou de refactor hors perimetre sans raison liee a la tache.

## Domaine metier

`internal/domain` est la source de verite des invariants applicatifs.

- Les entites valident leurs identifiants, relations, ordres, statuts et transitions.
- Les changements d'etat sont exposes par des methodes metier ; le service ne modifie pas librement les champs d'etat pour contourner une regle.
- Une lesson ne peut pas etre complete sans contenu genere.
- Un module n'est complet que si toutes ses lessons sont completes.
- Une formation n'est complete que si tous ses modules sont complets.
- La progression compte toutes les lessons dans le denominateur, y compris celles sans contenu ; elle est basee sur les lessons completees.
- Les reponses IA sont validees avant toute persistence.
- Les questions de clarification respectent le brief cible, les dependances, le nombre maximal de rounds, de questions et de tours IA.
- Les transitions de generation doivent rester coherentes avec les jobs, les retries et la version de tentative.
- Les erreurs sentinelles du domaine sont declarees dans `internal/domain/errors.go` et reutilisees avec `errors.Is`.

Une validation pure peut etre exposee quand elle est utile a plusieurs cas d'usage. Elle ne doit pas effectuer d'I/O ni dependre de l'heure systeme implicite.
Pour les regles temporelles, preferer une methode `ValidateAt(now)` ou injecter une clock au niveau du service.

## Contracts et services

### Contracts

- Placer une interface dans `internal/application/contract` uniquement lorsqu'un consommateur a besoin de l'abstraction.
- Utiliser les entites et types du domaine dans les ports ; ne pas exposer des rows sqlc, des DTO Gin ou des types OpenAI.
- Garder les erreurs applicatives stables et independantes de la presentation HTTP.
- Ajouter une nouvelle capacite a un port existant si elle appartient au meme concept ; ne pas multiplier les interfaces artificielles.

### Services

- Le service orchestre un cas d'usage : autorisation, chargement du contexte, appel des ports, transaction et persistence.
- Le service ne contient ni SQL, ni mapping de rows, ni details du SDK OpenAI.
- Les verifications d'ownership du principal sont faites avant de retourner ou modifier une ressource.
- Les appels aux modèles restent hors transaction SQL.
- Une transaction couvre les ecritures atomiques necessaires a une transition, jamais une attente externe longue.
- Conserver l'idempotence : une requete, un job, une tentative et une generation ne doivent pas produire de doublons lors d'une reprise.
- Separer les chemins commande et lecture quand leurs besoins de performance ou d'autorisation different.
- Les methodes de `CourseGeneratorService` restent groupees par responsabilite : commandes, execution de jobs, scheduling, persistence, tracking, validation.

## HTTP, auth et erreurs

- Toute route `/api` passe par le middleware bearer, qui dépend de `contract.Authenticator` et place le principal authentifié dans le contexte.
- Un handler parse et valide le path, la query et le body, appelle un service, puis mappe le resultat vers un DTO public.
- Un handler ne doit pas appeler directement un repository ou construire une transaction.
- Les DTO HTTP ne doivent pas exposer les payloads internes, les secrets, les erreurs SQL, les traces ou les details OpenAI.
- Le middleware d'erreur logge le contexte et la stack trace cote serveur, mais retourne une erreur publique sanitisee.
- Utiliser les bons statuts HTTP : `202` pour une generation acceptee, `400` pour une entree invalide, `401/403` pour l'authentification/autorisation,
  `404` pour une ressource absente ou inaccessible, `409` pour une transition metier impossible et `500/503` pour les erreurs serveur.
- Toute mutation longue doit etre representee par un job durable ; le handler ne doit pas attendre les appels IA.
- Toute mutation publique longue doit accepter et respecter l'idempotence lorsqu'un retry client est possible.
- Toute nouvelle route doit etre ajoutee au router, documentee dans OpenAPI et couverte par un test de presence/coverage.

## PostgreSQL, Goose et sqlc

Pour une modification de schema :

1. creer une nouvelle migration Goose forward-only dans `migrations/` ;
2. ne jamais reecrire une migration deja appliquee ;
3. ajouter les requetes nommees dans `internal/db/queries` ;
4. lancer `sqlc vet` puis `sqlc generate` ;
5. adapter les repositories et mappers dans `internal/infrastructure/postgres` ;
6. ajouter les tests unitaires de mapping et les tests PostgreSQL necessaires ;
7. verifier la migration depuis une base vide et sur une base deja migree.

Regles de persistence :

- Ne jamais modifier `internal/db/sqlc` a la main.
- Les repositories persistent et lisent ; ils ne decident pas du workflow metier.
- Les transactions sont obtenues via `contract.UnitOfWork` et controlees par le service.
- Ne pas hydrater automatiquement tout le graphe apres chaque ecriture.
- Utiliser des requetes batch ou `COPY` uniquement lorsque la cardinalite et le profil de l'operation le justifient ; une insertion simple reste preferable pour une seule ligne.
- Eviter le N+1 : pour un graphe, charger par lots avec `ANY($1)` ou une projection SQL dediee selon le cas d'usage.
- Ajouter les index correspondant aux filtres, ownership, idempotence, claims et parcours de pagination.
- Preserver les verrous et l'ordre de locking documentes : request avant claim, fencing par tentative et revalidation avant commit.
- Les migrations doivent etre reversibles lorsque cela est raisonnablement possible et ne doivent pas detruire silencieusement des donnees.

## Fournisseurs LLM et prompts

- Le worker choisit le fournisseur au démarrage et le passe au constructeur
  du générateur de cours. Les cas d’usage appellent `contract.CourseAIGenerator`.
- `internal/infrastructure/courseai` définit le port consommateur
  `LLMProvider`, les schémas de réponse et les DTO de génération. Chaque
  adaptateur possède son SDK, le format transmis et le classement des erreurs.
- Le domaine valide toujours l'objet mappe avant persistence ; le prompt ne remplace jamais une validation metier.
- Les prompts serveur vivent dans `prompts/` ou dans `PROMPTS_DIR` et sont chargés par `PromptStore`.
- Les prompts doivent imposer un JSON brut, le schema attendu, les valeurs enum autorisees, les bornes quantitatives et l'interdiction de texte hors JSON.
- Limiter le contexte transmis au modele aux informations necessaires au cas d'usage.
- Ne jamais logguer une cle API, un jeton d’accès ou un contenu utilisateur sensible en clair.
- Classifier les erreurs fournisseur pour distinguer les défauts permanents,
  les erreurs transitoires et les sorties invalides avec reprise bornée.

## Jobs, workers et concurrence

- `internal/infrastructure/jobs` gere les mecanismes generiques ; `internal/application/services` decide ce que signifie chaque `GenerationJobKind`.
- Une execution de job doit etre durable, idempotente, resumable et protegee par claim, lease et fencing token.
- Un worker ne doit persister un resultat que s'il detient encore le claim correspondant a la tentative courante.
- Le heartbeat renouvelle la lease pendant les appels longs ; une perte de claim arrete la persistence de l'ancien worker.
- La retry policy distingue erreur transitoire, erreur permanente, timeout, rate limit et sortie IA invalide.
- Le nombre de goroutines est borne par la configuration du worker pool ; ne pas lancer une goroutine non controlee par job.
- Les goroutines doivent respecter le contexte, terminer proprement et etre attendues au shutdown.
- Eviter les mutex globaux pour masquer un probleme de persistence ou de coordination. Utiliser PostgreSQL pour l'exclusion durable et un mutex uniquement pour un etat local necessaire.
- Les logs de cycle de vie d'un job contiennent au minimum `requestId`, `jobId`, `parentJobId`, `jobKind`, worker, tentative, duree, statut et erreur sanitisee.
- Les appels IA sont hors transaction ; la mise a jour du checkpoint et du resultat se fait dans une transaction courte.

## Tests

Les tests doivent verifier le comportement observable et les invariants, pas recopier l'implementation privee.

- Tests de domaine dans `internal/domain`, sans mock d'infrastructure.
- Tests de service avec ports en memoire ou fakes explicites pour les cas d'usage, l'autorisation, l'idempotence et les transitions.
- Tests HTTP pour validation, status codes, sanitisation et couverture OpenAPI.
- Tests du générateur pour les schémas, les mappings et les sorties invalides.
  Les tests OpenAI et Bedrock vérifient leurs contrats HTTP et leurs erreurs.
- Tests PostgreSQL dans `tests/integration/postgres`, avec les migrations reelles et une base isolee.
- Tests workers avec concurrence, heartbeat, expiration de lease, retry, fencing, shutdown et absence de race.
- Ajouter un test de regression pour chaque bug corrige et couvrir les branches d'erreur importantes.
- Ne pas utiliser de temps reels, sleeps arbitraires ou reseau externe dans les tests unitaires ; injecter une clock et des dependances controllables.
- Les tests doivent rester deterministes et nettoyer leurs ressources.

## Verification obligatoire

Depuis `backend`, avant de terminer une tache :

```powershell
gofmt -w <changed-go-files>
go vet ./...
staticcheck ./...
go test -count=1 ./...
go test -race ./...
sqlc vet
make test-integration
```

Selon la modification :

- schema ou requetes : `sqlc generate`, puis revue du diff genere ;
- route ou DTO : tests HTTP et verification OpenAPI ;
- worker ou service de generation : tests unitaires, race detector et tests de reprise ;
- configuration : tests des variables absentes, invalides et des valeurs par defaut ;
- changement de dependance : verifier `go.mod`, `go.sum`, build API et build worker.

Si une verification ne peut pas etre executee, l'indiquer explicitement avec la cause et le risque restant.

## Workflow de modification

Avant d'editer :

1. lire `docs/architecture.md` et les fichiers du package concerne ;
2. verifier l'etat du schema, des ports et des tests existants ;
3. identifier la couche proprietaire de la regle ;
4. definir le test de regression attendu.

Pendant l'implementation :

1. modifier la couche la plus interne possible ;
2. conserver les interfaces et adapters existants quand ils suffisent ;
3. garder les changements atomiques et lisibles ;
4. mettre à jour la documentation, OpenAPI et les migrations selon le contrat.

Avant livraison :

1. relire les erreurs et transitions comme un utilisateur concurrent ou apres redemarrage ;
2. verifier qu'aucun secret, stack trace ou payload interne n'est expose ;
3. executer les verifications pertinentes puis la suite complete ;
4. signaler les limites restantes, les tests non executes et les migrations non appliquees.

## Interdictions rapides

- Pas d'import infrastructure dans `domain`, `contract` ou `service`.
- Pas de modification manuelle de `internal/db/sqlc`.
- Pas de logique metier dans `cmd`, les handlers ou les repositories.
- Garder les appels aux modèles hors des transactions SQL.
- Pas de job non idempotent, non fence ou non reclaimable.
- Pas de `panic` pour une erreur d'execution normale.
- Pas de secrets dans le depot, les prompts, les logs ou les reponses HTTP.
- Pas de nouvelle abstraction sans consommateur concret, invariant propre ou duplication significative.

## Definition of done

Une tache backend est terminee lorsque :

- la regle metier est au bon endroit et reste testable ;
- les dependances respectent l'architecture ;
- les erreurs sont contextualisees et sanitisees a la frontiere HTTP ;
- les mutations sont autorisees, idempotentes et transactionnelles ;
- les jobs peuvent reprendre apres timeout ou redemarrage ;
- les migrations et le code genere sont coherents ;
- les tests de regression et les tests de concurrence pertinents existent ;
- la documentation et le journal des changements IA sont à jour ;
- les controles de verification ont ete executes ou leurs limites sont documentees.


