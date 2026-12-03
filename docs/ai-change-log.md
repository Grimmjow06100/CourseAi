# Journal des changements IA

Ce journal du dépôt permet de retrouver qui a changé quoi, où, quand et pour
quelle raison. Le suivi commence le 26 novembre 2026.

## Comment ajouter une entrée

Ajouter les entrées en bas du fichier. Une entrée couvre un lot cohérent
ou une décision qui engage le projet. Un lot peut regrouper plusieurs fichiers
si chacun est identifié. Une décision sans modification de fichier a aussi
sa place ici. Consigner l'état du lot à la passation, y compris s'il est partiel.

- **Horodatage et titre.** En-tête de niveau 2 au format
  `AAAA-MM-JJTHH:mm:ss+HH:mm — Titre court` avec le décalage horaire réel.
- **Auteur.** Nom de l'agent et rôle. Pour un lot délégué, reprendre l'auteur
  et l'heure indiqués dans sa passation.
- **Motif et résultat.** Demande, problème ou objectif, puis résultat concret.
- **Fichiers.** Chemins relatifs au dépôt et nature du changement pour chaque
  fichier, avec ancien et nouveau chemins en cas de déplacement. Indiquer
  explicitement si aucun fichier de travail n'a changé.
- **Décisions.** Choix, justification et conséquence. Préciser l'auteur ou
  la source lorsqu'une décision vient du demandeur ou d'un autre contributeur.
- **Vérification et état.** Contrôles réellement exécutés et résultats.
  Mentionner les limites utiles à la reprise et les opérations externes qui
  ont eu lieu. Ajouter une référence Git ou une issue si elle existe.

Comparer le diff au point de départ du lot pour distinguer ses propres
changements des modifications déjà présentes. Utiliser des références
sans reproduire de valeurs secrètes ou de données privées. Ajouter une nouvelle
entrée liée à l'ancienne pour consigner une correction, une annulation ou
un contrôle ultérieur. L'ajout courant au journal ne nécessite pas d'entrée
supplémentaire.

## 2026-11-26T18:09:39+01:00 — Instaurer le suivi des changements IA

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Le demandeur veut pouvoir retrouver les interventions
  des agents et les raisons de leurs décisions. Le dépôt dispose désormais
  d'un journal horodaté avec un format de passation commun.
- **Fichiers.**
  - `docs/ai-change-log.md` ajouté avec le format du journal et cette entrée.
  - `AGENTS.md` modifié pour rendre la tenue du journal obligatoire.
  - `.agents/README.md` modifié pour horodater les passations et attribuer
    chaque lot à son auteur.
  - `docs/README.md` modifié pour rendre le journal accessible depuis l'index.
  - `docs/context-bootstrap.md` modifié pour intégrer le journal à la reprise
    d'un lot.
  - `TASKS.md` modifié pour consigner la mise en place du suivi.
- **Décisions.** Conserver les entrées précédentes et ajouter les corrections
  à leur suite pour préserver la chronologie. Confier l'écriture du journal
  partagé à l'agent principal pour éviter les éditions concurrentes.
  Conserver `TASKS.md` comme vue d'ensemble des tâches.
- **Vérification et état.** Cinq références locales vers le journal vérifiées.
  `git diff --check` réussi sur les fichiers modifiés. Tâche documentaire
  terminée.

## 2026-11-26T18:29:15+01:00 — Supprimer TASKS.md

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Le demandeur a demandé la suppression de `TASKS.md`.
  Le fichier a été supprimé et les instructions de suivi renvoient au journal
  des changements IA.
- **Fichiers.**
  - `TASKS.md` supprimé.
  - `AGENTS.md` et `backend-go/AGENTS.md` modifiés pour retirer l'obligation
    d'entretien de la liste des tâches.
  - `.agents/README.md` et `.agents/skills/course-ai-bootstrap/SKILL.md`
    modifiés pour aligner le processus de passation sur le journal.
  - `README.md`, `docs/README.md` et `docs/context-bootstrap.md` modifiés
    pour retirer les liens et références de reprise actifs.
  - `scripts/context-report.ps1` modifié pour vérifier la présence du journal
    et lire les fichiers sous le dossier backend actuel, `backend-go/`.
  - `docs/ai-change-log.md` modifié pour retirer son ancien lien et consigner
    la suppression.
- **Décision.** À la demande de l'utilisateur, retirer le fichier de la copie
  de travail et conserver les mentions datées dans l'historique documentaire.
- **Vérification et état.** Absence du fichier et des références actives
  vérifiée. Le rapport contextuel retrouve les documents requis et le
  validateur du skill de reprise passe. `git diff --check` passe.

## 2026-11-26T19:47:20+01:00 — Aligner les chemins et alléger les consignes

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Le demandeur souhaite retirer les liens vers les skills
  disparus, utiliser `backend/` et distinguer les règles partagées des consignes
  propres à son poste. Le dossier Go a été déplacé et les règles de la racine
  tiennent en 48 lignes.
- **Fichiers.**
  - `backend-go/**` déplacé vers `backend/**` selon le même chemin relatif.
    L'inventaire des 281 chemins suivis est disponible avec
    `git ls-tree -r --name-only b4c5df2 -- backend-go`.
  - `backend/go.mod` et les 138 fichiers Go qui utilisaient l'ancien préfixe
    du module ont été alignés sur le nouveau. La liste de départ est donnée
    par `git grep -l -F github.com/Grimmjow06100/course-ai/backend-go b4c5df2 -- ':(glob)backend-go/**/*.go'`.
    Le fichier `backend/internal/service/generation_tracking.go` a également
    été normalisé par `gofmt`.
  - `backend/AGENTS.md`, `backend/README.md` et
    `backend/docs/api-worker-deployment.md` adaptés au nouvel emplacement.
  - `.github/workflows/backend-go-ci.yml` et `.github/workflows/frontend-ci.yml`
    mis à jour pour les chemins du build et les déclencheurs.
  - `frontend/package.json` et `scripts/context-report.ps1` adaptés pour
    trouver OpenAPI et le module Go. Le rapport vérifie aussi la présence des
    consignes par composant.
  - `AGENTS.md` allégé et `frontend/AGENTS.md` ajouté pour les règles React,
    UI et tests.
  - `.agents/README.md`, `.agents/agents/backend.md`,
    `.agents/agents/frontend.md` et `.agents/agents/platform.md` alignés sur
    les consignes et les chemins réellement présents.
  - `README.md`, `docs/README.md`, `docs/context-bootstrap.md` et
    `docs/cloud-native-baseline.md` alignés sur les chemins actifs.
  - `.gitignore` modifié pour ignorer `.local/`.
    `.local/agents/vault.md` ajouté avec les consignes propres à ce poste.
  - `docs/ai-change-log.md` complété avec cette entrée.
- **Décisions.** Conserver les mentions historiques dans les audits datés et
  le journal. Conserver le nom du workflow backend existant et actualiser ses
  chemins. Laisser le réglage des services Railway à un travail de déploiement.
- **Vérification et état.** Les 281 chemins suivis ont été retrouvés au nouvel
  emplacement. Le rapport de contexte, 49 liens locaux, la règle d'ignorance
  Git, `gofmt` sur les 138 fichiers Go édités et la régénération OpenAPI sans
  diff passent. Les vérifications Go sont en cours. Le sandbox refuse l'accès
  à Docker pour l'intégration PostgreSQL.

## 2026-11-26T19:56:49+01:00 — Vérifier le renommage du backend

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Terminer la vérification du lot précédent. Les
  25 cibles d'import internes existent au nouvel emplacement. Les tests Go
  standards, le garde d'architecture, `go vet` et `sqlc vet` réussissent.
- **Fichiers.** Seule cette entrée a été ajoutée au journal.
- **Décisions.** Conserver la chaîne d'outils du projet pendant le renommage.
- **Vérification et état.** `staticcheck` échoue sur la version des données
  exportées par Go 1.27.4. Le contrôle avec `-race` a été arrêté avant
  résultat après plusieurs minutes sans sortie. L'intégration PostgreSQL
  reste à rejouer dans un environnement ayant accès à Docker.

## 2026-11-28T11:12:30+01:00 — Préciser les passations entre sous-agents

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Le demandeur a validé les quatre mesures proposées.
  Le guide précise désormais le contenu d'une délégation, la version du
  contrat OpenAPI transmise, le traitement des chevauchements et les attentes
  de la revue intégrée.
- **Fichiers.** `.agents/README.md` modifié dans la section Collaboration.
  `docs/ai-change-log.md` complété avec cette entrée.
- **Décisions.** Identifier la base avec Git et le contrat OpenAPI avec son
  empreinte SHA-256. Séquencer les écritures qui se chevauchent dans la copie
  partagée. Réserver les worktrees aux lots indépendants dont les prérequis
  figurent déjà dans le commit de départ.
- **Vérification et état.** Commandes Git de lecture et de vérification,
  calcul de l'empreinte OpenAPI, présence des scripts npm et liens locaux du
  guide vérifiés. Tâche documentaire terminée.

## 2026-11-28T12:38:31+01:00 — Encadrer les permissions de revue et de livraison

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Le demandeur a validé la procédure de sécurité
  proposée. La revue utilise une session en lecture seule et les accès
  du profil plateforme sont définis selon la mission.
- **Fichiers.**
  - `.agents/README.md` documente le lancement de la session de revue,
    la passation et le traitement des constats.
  - `.agents/agents/reviewer.md` définit le mode de session attendu et
    renvoie les corrections à l'agent principal.
  - `.agents/agents/platform.md` précise les accès pour la préparation
    locale, l'inspection distante et le déploiement.
  - `docs/ai-change-log.md` complété avec cette entrée.
- **Décisions.** Appliquer les permissions au lancement de la session Codex
  et conserver les identifiants de production dans le mécanisme de
  déploiement prévu.
- **Vérification et état.** Options confirmées par `codex --help`,
  13 liens locaux et structure Markdown vérifiés. Aucune session de revue
  ni opération distante n'a été exécutée.

## 2026-11-28T12:53:42+01:00 — Rendre le garde de lease obligatoire

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Le service découvrait le garde de lease à l'exécution.
  Le port des jobs transactionnels exige désormais `LockClaim`, ce qui
  permet au compilateur de refuser un adaptateur incomplet.
- **Fichiers.**
  - `backend/internal/contract/generation_jobs.go` et
    `backend/internal/contract/runtime.go` définissent et exposent le port.
  - `backend/internal/infrastructure/postgres/assertions.go`,
    `backend/internal/infrastructure/postgres/generation_job_repository.go` et
    `backend/internal/infrastructure/postgres/repositories.go` alignent
    l'adaptateur et ses assertions de compilation.
  - `backend/internal/service/generation_transaction.go` appelle le garde
    typé au lieu de vérifier la capacité au runtime.
  - `backend/internal/service/course_generation_pipeline_test.go`,
    `backend/internal/service/course_generator_service_test.go`,
    `backend/internal/service/generation_job_queries_test.go` et
    `backend/internal/service/generation_commands_test.go` alignent les
    doublures de test sur le port.
  - `backend/internal/service/generation_consistency_test.go` couvre le
    refus d'un claim perdu sans persistance du contenu.
  - `backend/docs/architecture.md` et `docs/ai-change-log.md` documentent
    le changement.
- **Décisions.** Conserver le port de queue du worker et effectuer les deux
  contrôles sur la même queue transactionnelle. Préserver le verrou sur la
  demande, le contrôle de tentative, puis le verrou sur le claim et la
  revalidation avant commit.
- **Vérification et état.** Formatage Go et tests ciblés du service, de
  l'adaptateur PostgreSQL et du garde d'architecture réussis. La suite
  complète et le test PostgreSQL isolé sont en cours de vérification.

## 2026-11-28T13:00:43+01:00 — Corriger le graphe de dépendances et valider le fencing

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Le scan initial de la copie candidate avec Go 1.27.4
  trouvait cinq vulnérabilités atteignables dans `x/net` v0.57.0.
  Le scan Linux final de 34 modules et de la bibliothèque standard ne
  signale aucune vulnérabilité, y compris au niveau des modules requis.
- **Fichiers.**
  - `backend/go.mod` et `backend/go.sum` fixent Go 1.27.4, `x/net` v0.62.0
    et `x/crypto` v0.59.0. Les versions transitives de `x/sync`, `x/sys`
    et `x/text` ont été résolues par Go et les sommes synchronisées.
  - `backend/Dockerfile` utilise le tag de build Go 1.27.4.
  - `.github/workflows/backend-go-ci.yml` et `backend/makefile` passent
    à Staticcheck v0.8.2, compatible avec le format de données de Go 1.27.4.
  - `README.md` et `backend/README.md` reflètent la version minimale de Go.
  - `backend/tests/integration/postgres/generation_consistency_test.go`
    aligne les horodatages de la fixture de demande et de formation sur
    l'horloge du service. La première suite se bloquait sur la validation
    des horodatages avant d'exercer le fencing.
  - `docs/cloud-native-baseline.md` et `docs/ai-change-log.md` consignent
    la vérification.
- **Décisions.** Utiliser les versions stables corrigées pour couvrir les
  avis plus récents de `x/net` et retirer l'avis OpenPGP signalé au niveau
  de l'ancien module `x/crypto`. Corriger la fixture en conservant
  l'invariant d'horodatage en production.
- **Vérification et état.** `go mod verify`, `sqlc vet`, Staticcheck v0.8.2,
  le scan final Linux et les builds Linux API/worker réussis. Les 17 migrations
  et toute l'intégration PostgreSQL passent sur une base jetable, notamment
  le rollback à expiration du lease avant commit. Les deux conteneurs de
  test ont été arrêtés et supprimés. Le détecteur de courses et le dernier
  rejeu des tests standards sur le graphe final sont en cours.

## 2026-11-28T13:07:45+01:00 — Clore les vérifications Go

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Les derniers contrôles de la copie candidate sont
  terminés. Le rejeu des tests standards sur le graphe final, `go vet` et
  la suite Go avec `-race` ont tous renvoyé un code de succès.
- **Fichiers.** Seule cette entrée a été ajoutée à `docs/ai-change-log.md`.
- **Décisions.** Conserver la validation de la CI hébergée comme étape
  suivante du commit candidat.
- **Vérification et état.** `go mod tidy -diff`, `go mod verify`, le contrôle
  de formatage des 12 fichiers Go édités et `git diff --check` réussissent.

## 2026-11-29T12:41:03+01:00 — Redémarrer le frontend par les composants

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Retirer l’application React existante pour reprendre
  le chat, le quiz et l’affichage d’une formation séparément. Vite monte un
  atelier vide qui sert de point de composition jusqu’à leur validation.
- **Fichiers.**
  - Les anciennes sources, les scénarios E2E, le logo et le script de mesure
    ont été retirés de `frontend/src/`, `frontend/tests/`, `frontend/public/`
    et `frontend/scripts/`. Les 152 fichiers présents au moment du retrait
    sont récupérables aux mêmes chemins sous `.tmp/frontend-before-reset-20261129/`
    à la racine du dépôt, hors suivi Git. Les six suppressions déjà présentes
    avant l’archivage sont récupérables dans Git au commit `b4c5df2c`.
  - `frontend/src/main.tsx`, `frontend/src/index.css`,
    `frontend/src/app/component-workbench.tsx` et `frontend/index.html`
    composent l’atelier et ses styles de base.
  - `frontend/src/app/component-workbench.test.tsx`,
    `frontend/src/test/setup.ts` et `frontend/tests/e2e/component-workbench.spec.ts`
    couvrent le démarrage en environnement de test et dans le navigateur.
  - `frontend/vite.config.ts`, `frontend/playwright.config.ts`,
    `frontend/eslint.config.js`, `frontend/.env.example`,
    `frontend/.env.production.example` et `.github/workflows/frontend-ci.yml`
    retirent les dépendances de configuration de l’ancienne application.
  - `README.md`, `docs/context-bootstrap.md`, `frontend/AGENTS.md`,
    `frontend/README.md` et `frontend/docs/architecture.md` décrivent la reprise.
    `scripts/context-report.ps1` accepte un modèle sans variable et ce journal
    retrace le retrait.
- **Décisions.** Conserver les dépendances verrouillées, la garde d’imports,
  les tokens shadcn/ui, l’utilitaire `cn` et les types générés du contrat
  OpenAPI. Valider les composants avec des données locales avant de réintroduire
  les pages, les appels API, TanStack Router et la composition Clerk.
- **Vérification et état.** Sous Node 24.22.3, `npm run api:check`,
  `npm run lint`, Prettier, `npm test` et `npm run build` avec le typage
  réussissent. Le rapport de contexte trouve les documents attendus et zéro
  variable frontend. Le premier passage Playwright a cherché Chromium dans le
  cache du sandbox. Le rejeu avec le cache Chromium de la machine est en cours.

## 2026-11-29T12:44:13+01:00 — Valider l’atelier dans Chromium

- **Auteur.** Codex, agent principal.
- **Motif et décision.** Vite pouvait choisir un autre port si 4180 était
  occupé, tandis que Playwright attendait toujours sur 4180. L’option
  `--strictPort` rend le conflit immédiatement visible.
- **Fichiers.** `frontend/playwright.config.ts` et `docs/ai-change-log.md`.
- **Vérification et état.** Après l’arrêt des essais précédents, les trois
  tests Playwright passent sur Chromium à 390, 768 et 1440 pixels. Ils
  vérifient le rendu, l’absence de débordement horizontal, d’erreurs JavaScript
  et de requêtes externes. Prettier et `git diff --check` réussissent.

## 2026-11-30T17:01:12+01:00 — Centraliser les sous-agents et leur coordination

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Sur demande, centraliser dans `.codex/agents/` les
  consignes de rôle et la coordination des quatre profils Codex.
- **Fichiers.**
  - `.codex/agents/course_ai_backend.toml`,
    `.codex/agents/course_ai_frontend.toml`,
    `.codex/agents/course_ai_platform.toml` et
    `.codex/agents/course_ai_reviewer.toml` incorporent les consignes des
    fiches `.agents/agents/{backend,frontend,platform,reviewer}.md`, retirées.
  - `.codex/agents/README.md` reprend le guide de `.agents/README.md` avec les
    liens vers les TOML. `AGENTS.md` et `docs/README.md` pointent vers ce guide.
  - `docs/ai-change-log.md` consigne le déplacement. Les neuf fichiers
    d'origine, encore hors suivi Git, sont sauvegardés dans
    `.tmp/agent-profiles-before-consolidation-20261130/original/`.
- **Décisions.** Conserver les noms de profils, la passation OpenAPI par
  empreinte, l'attribution des fichiers et la revue dans une session Codex
  en lecture seule. Placer les consignes spécifiques dans chaque TOML et les
  règles de délégation dans le guide commun.
- **Vérification et état.** Les quatre TOML sont analysables, les liens
  locaux du guide résolvent et les chemins cités dans les profils existent.
  La recherche ne trouve plus d'ancien lien actif. Le rapport de contexte
  et `git diff --check` passent. Aucun sous-agent n'a été lancé pour ce contrôle.

## 2026-11-30T17:06:06+01:00 — Déclarer les profils équivalents dans Claude Code

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Donner à Claude Code les quatre rôles de Course AI
  et les mêmes règles de passation.
- **Fichiers.**
  - `CLAUDE.md` importe `AGENTS.md` et renvoie au guide Claude Code.
  - `.claude/agents/course-ai-backend.md`,
    `.claude/agents/course-ai-frontend.md`,
    `.claude/agents/course-ai-platform.md` et
    `.claude/agents/course-ai-reviewer.md` déclarent les quatre rôles.
  - `.claude/README.md` décrit la délégation, la passation OpenAPI et la
    remise du diff au reviewer. `docs/README.md` et ce journal référencent
    la configuration.
- **Décisions.** Utiliser un import pour partager les consignes générales.
  Autoriser uniquement `Read`, `Grep` et `Glob` au reviewer. L’agent principal
  lui fournit le diff et les chemins des fichiers nouveaux.
- **Vérification et état.** Le YAML des quatre profils, les noms, les liens,
  l’import d’`AGENTS.md` et la liste d’outils du reviewer ont été vérifiés.
  Le rapport de contexte passe. Le CLI installé répond en version 2.0.1
  avec un dossier de configuration temporaire. Le chargement des profils et
  une délégation réelle n’ont pas été testés dans une session Claude.

## 2026-12-02T17:42:14+01:00 — Documenter la refactorisation cloud-native

- **Auteur.** Codex, agent principal.
- **Motif et résultat.** Décliner l’architecture retenue par l’utilisateur
  en neuf lots et quarante problèmes, avec les preuves attendues en local,
  au MVP cloud et en production.
- **Fichiers.** Onze notes ont été créées dans le dossier du vault
  `Project/Course-Ai/Cloud Migration AWS/Plan de refactorisation cloud-native/`.
  L’index `00 - Index et feuille de route.md` liste les dix notes thématiques.
  `docs/ai-change-log.md` consigne le travail documentaire dans le dépôt.
- **Décisions.** Le plan retient SQS pour le transport et PostgreSQL pour
  l’état durable des jobs, selon la cible donnée. Il propose une file Standard
  et un outbox transactionnel, traite Cognito dans un lot séparé et réserve
  Terraform à un laboratoire dont l’état est distinct de CDK.
- **Vérification et état.** Rapport de contexte et points d’entrée vérifiés.
  Les onze notes, les quarante identifiants, les neuf portes de sortie, les
  liens internes et les empreintes des copies dans le vault ont été contrôlés.
  La couverture de l’image AWS Emulator, les scénarios cloud et les portes de
  livraison restent à valider pendant l’implémentation.

## 2026-12-02T18:59:36+01:00 — Intégrer OpenTelemetry au plan de migration

- **Auteur et motif.** Codex, agent principal. Transformer les écarts de l’audit
  d’observabilité backend en travaux et critères de sortie par environnement.
- **Fichiers.** Dans le vault, `Project/Course-Ai/Plan de refactorisation cloud-native/`,
  ajout de `11 - Observabilité applicative OpenTelemetry.md` et mise à jour des
  notes 00 à 08 et 10. Cette entrée retrace le lot dans le dépôt.
- **Décisions.** Prévoir les trois providers Go et OTLP dès le local, la
  corrélation durable outbox/SQS au lot transport, le diagnostic Cognito au lot
  identité et l’export CloudWatch au MVP. Ajouter P-41 à P-50, avec tests de
  compatibilité de schéma, de redaction et de panne de collecte.
- **Vérification et limites.** Relecture de l’audit et des sources officielles,
  neuf lots et cinquante identifiants vérifiés, relecture des notes écrites.
  Il s’agit d’un changement documentaire. L’instrumentation et son export
  seront vérifiés lors des lots d’implémentation.

## 2026-12-02T19:01:41+01:00 — Vérifier les liens du plan dans le vault

- **Auteur et motif.** Codex, agent principal. Corriger deux liens devenus
  obsolètes après le déplacement du plan.
- **Fichiers et décision.** Dans le vault, les notes 00 et 10 renvoient à la
  cible déjà décrite dans le plan.
- **Vérification.** 40 wikiliens et trois liens Markdown locaux résolvent.

## 2026-12-02T19:24:26+01:00 — Planifier la configuration de plusieurs fournisseurs LLM

- **Auteur et motif.** Codex, agent principal. Vérifier le couplage de Course AI
  à OpenAI et prévoir un fournisseur de test ainsi qu’une option Bedrock.
- **Constat.** Le worker compose un unique adaptateur OpenAI. Le service
  utilise déjà le port métier `CourseAIGenerator`. Prompts, schémas, mapping et
  appel au SDK sont encore réunis dans `backend/internal/infrastructure/openai`.
- **Fichiers.** Dans le vault, `Project/Course-Ai/Plan de refactorisation cloud-native/`,
  ajout de `12 - Fournisseurs LLM et option Amazon Bedrock.md`. Mise à jour
  des notes 00, 01, 02, 03, 05, 06, 07, 08, 10 et 11. Cette entrée retrace le
  travail documentaire dans le dépôt.
- **Décisions.** Conserver `CourseAIGenerator` et prévoir un port `LLMProvider`
  sous le générateur partagé, avec OpenAI pour la parité, `MockProvider` pour
  le local et la CI, et Bedrock comme candidat à qualifier avant promotion.
  Garder les validations des sorties, les retries et le fencing des jobs.
- **Vérification et limites.** Lecture de la composition du worker, des
  contrats Go et des schémas de réponse. Les notes écrites, leurs
  liens, P-51 à P-58 et les neuf portes de sortie ont été contrôlés. Le choix
  du modèle Bedrock et sa compatibilité restent à démontrer.

## 2026-12-03T12:56:28+01:00 — Préparer le commit de référence de P-01

- **Auteur et motif.** Codex, agent principal. Figer les travaux en cours
  sur `refactor/aws-cloud-native-migration` avant de commencer la migration.
- **Fichiers inclus.** Renommage de `backend-go/` en `backend/`, socle
  d'expérimentation `frontend/`, `docker-compose.yml`, workflows GitHub
  Actions et documentation de reprise, dont les consignes et les profils
  Codex et Claude. Le départ historique est `b4c5df2c98fadd1a125b41f9fb84c100cb892bc0`.
- **Décision.** `.github/workflows/backend-ci.yml` utilise son nom actuel
  dans les filtres et vérifie aussi les pushs sur la branche de migration.
  Les deux workflows construisent et vérifient le code sans publication d'image.
  Une ligne de sortie du terminal a été retirée de `backend/AGENTS.md`.
  `frontend/tests/e2e/component-workbench.spec.ts` rétablit le contrôle
  de démarrage de l'atelier dans les trois configurations Playwright existantes.
  `scripts/context-report.ps1` traite le HEAD détaché des checkouts de contrôle.
- **Vérification et limites.** Rapport de contexte relu, tests Go réussis et
  `govulncheck` sans vulnérabilité détectée. Côté frontend, TypeScript,
  formatage, lint, test unitaire, build et les trois scénarios Playwright
  ont réussi. L’empreinte et les preuves sont consignées dans les notes du lot 0.
