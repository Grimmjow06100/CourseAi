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

## 2026-12-03T15:35:49+01:00 — Clôturer P-01 après la validation de la CI

- **Auteur et motif.** Codex, agent principal. Confirmer les preuves de P-01
  après la publication du commit candidat par l’utilisateur.
- **Décision.** Retenir `a2e27d23401bb31eb2af83f0d49c589eb1d1fa19` sur
  `refactor/aws-cloud-native-migration` comme point de départ de la migration.
- **Fichiers.** `docs/ai-change-log.md` et, dans le vault sous
  `Project/Course-Ai/Plan de refactorisation cloud-native/`, les notes
  `00 - Index et feuille de route.md`, `02 - Registre des problèmes.md` et
  `10 - Décisions et pilotage.md`. Elles consignent le statut, le SHA et les preuves.
- **Vérification et limites.** Checkout indépendant et inventaire déjà
  vérifiés. GitHub Actions confirme, pour ce SHA et l’événement `push`, le
  succès de [Backend Go CI](https://github.com/Grimmjow06100/CourseAi/actions/runs/47103822033)
  et de [Frontend CI](https://github.com/Grimmjow06100/CourseAi/actions/runs/47103821792).
  P-02 reste ouvert pour le choix de version RDS et la preuve de restauration.

## 2026-12-03T17:07:15+01:00 — Solder P-02 par décision de pilotage

- **Auteur et motif.** Codex, agent principal, consigne la décision de
  l’utilisateur de solder P-02 et de passer au cadrage D-01.
- **Fichiers.** `docs/ai-change-log.md` et, dans `Project/Course-Ai/Plan de
  refactorisation cloud-native/` du vault, `02 - Registre des problèmes.md`
  et `10 - Décisions et pilotage.md`.
- **Vérification et limites.** `docker-compose.yml` et
  `.github/workflows/backend-ci.yml` déclarent `postgres:18.3` dans la copie
  de travail. La clôture est enregistrée par décision et la preuve de
  restauration est écartée pour cette clôture. Les choix de D-01 sont à valider.

## 2026-12-03T17:26:48+01:00 — Acter le parcours local comme périmètre de D-01

- **Auteur et motif.** Codex, agent principal, consigne le périmètre local
  demandé par l’utilisateur pour adapter le code à la cible cloud-native.
- **Décision.** Les lots L1 à L4 apportent un démarrage local, le transport
  SQS émulé, la connexion Cognito et les composants de collecte, de lecture
  et de quiz. Le parcours de preuve relie ces composants au worker et
  vérifie la séparation des comptes. Le compte, la région, le domaine et
  le budget du MVP seront cadrés avec les lots de déploiement AWS.
- **Fichiers.** `docs/ai-change-log.md` et, dans `Project/Course-Ai/Plan de
  refactorisation cloud-native/` du vault, `00 - Index et feuille de route.md`
  et `10 - Décisions et pilotage.md`.
- **Vérification et limites.** Relecture des notes et du lien D-01. Le code
  actuel compose Clerk et un worker alimenté par PostgreSQL. La SPA expose
  l’atelier initial. Le parcours local décrit reste à implémenter.

## 2026-12-03T23:02:20+01:00 — Installer les dépendances applicatives de migration

- **Auteur et motif.** Codex, agent principal. Préparer les dépendances
  de SQS, de la connexion Cognito et de l’observabilité du parcours local.
- **Fichiers.** `backend/go.mod`, `backend/go.sum`, `frontend/package.json`,
  `frontend/package-lock.json`, `frontend/docs/architecture.md` et ce journal.
- **Décisions.** Ajout des modules AWS SDK Go v2 pour SQS, de JWX v3 et du
  SDK OpenTelemetry avec les exporteurs OTLP/HTTP et le pont `slog`.
  Ajout de `oidc-client-ts` et `react-oidc-context` et retrait de
  `@clerk/react` et `@clerk/localizations`, sans imports côté frontend.
  Le Go SDK Clerk sert encore aux routes authentifiées de l’API. Les
  nouveaux modules Go seront directs après branchement de leurs imports.
- **Vérification et limites.** `go mod verify`, la compilation des nouvelles
  bibliothèques et `go test -mod=readonly -count=1 ./...` ont réussi. Sous
  Node 24, les imports OIDC se chargent et TypeScript, lint, contrôle de
  formatage, Vitest et build passent. Les intégrations SQS, Cognito et
  OpenTelemetry restent à réaliser dans leurs lots.

## 2026-12-04T22:59:48+01:00 — Remplacer l’authentification Clerk par Cognito

- **Auteur et motif.** Codex, agent principal. Brancher la connexion Cognito
  de la SPA et l’authentification de l’API derrière une frontière indépendante
  du fournisseur.
- **Décisions.** Le middleware HTTP dépend de `contract.Authenticator`. Seule
  la composition de l’API choisit Cognito. Le vérificateur contrôle signature
  et claims avec un cache de clés JWKS et renvoie un identifiant propriétaire
  dérivé de l’émetteur et du sujet. La migration `00018` renomme les colonnes
  et les index en préservant les anciennes valeurs. Leur réattribution à des
  comptes Cognito exige une correspondance vérifiée. Le worker continue à
  gérer les jobs pour leurs propriétaires existants.
- **Fichiers backend.** `backend/cmd/api/app.go`, `backend/internal/config/`,
  `backend/internal/contract/`, `backend/internal/domain/`,
  `backend/internal/service/`, `backend/internal/infrastructure/auth/`,
  `backend/internal/infrastructure/http/` et `backend/internal/infrastructure/postgres/`
  pour le contrat de principal, le nouvel adaptateur, les contrôles HTTP,
  les propriétaires, leurs mappers et les tests. `backend/migrations/00018_neutral_ownership.sql`,
  `backend/sqlc.yaml`, `backend/internal/db/queries/{courses,generation_requests,ownership}.sql`
  et `backend/internal/db/sqlc/` pour le schéma et le code généré.
  `backend/tests/architecture/dependencies_test.go` et les tests PostgreSQL
  associés couvrent la dépendance au contrat et l’isolation des propriétaires.
  Le SDK Clerk a été retiré de `backend/go.mod` et `backend/go.sum`.
- **Fichiers frontend.** `frontend/src/features/authentication/`,
  `frontend/src/main.tsx`, `frontend/src/shared/api/schema.gen.ts`,
  `frontend/vite.config.ts`, `frontend/playwright.config.ts` et
  `frontend/tests/e2e/cognito-session.spec.ts`. La SPA utilise PKCE,
  vérifie l’accès par `GET /api/session` et isole l’atelier autonome en
  développement. Les modèles `.env`, les README, les consignes des composants,
  `docs/context-bootstrap.md`, `backend/docs/{architecture,api-worker-deployment}.md`
  et `frontend/docs/architecture.md` décrivent le nouveau branchement.
- **Configuration locale.** Les paramètres publics du client Cognito fourni
  sont dans `backend/.env` et `frontend/.env.local`, ignorés par Git. Vite
  charge la paire HTTPS de `.local/cognito/` pour les retours sur localhost.
  L’utilisateur a ajouté le retour HTTPS de déconnexion dans Cognito.
- **Vérification et limites.** Tests Go avec détecteur de courses, `go vet`,
  Staticcheck v0.8.2, `sqlc vet` et régénérations SQL/OpenAPI reproductibles. Migrations sur
  PostgreSQL 18.3 depuis une base vide et depuis le schéma version 17 avec
  données, puis intégration PostgreSQL réussie. TypeScript, lint, Vitest et
  build Vite passent. Six scénarios Playwright exercent l’atelier et le
  parcours PKCE avec vérification API et déconnexion simulées. Le lancement
  HTTPS local redirige vers le vrai formulaire Cognito et le retour HTTPS
  de déconnexion est accepté. L’échange réel de jetons reste à vérifier avec
  un compte du pool. La migration a été exercée sur des bases jetables.

## 2026-12-05T00:11:25+01:00 — Auditer le backend pour l’outbox PostgreSQL et SQS

- **Auteur et motif.** Codex, agent principal. Cartographier les changements de code et de base nécessaires au lot L2 demandé par l’utilisateur.
- **Fichiers modifiés.** Ce journal et, dans le vault, `Project/Course-Ai/Technical/Audit backend - Outbox PostgreSQL et SQS.md`.
- **Périmètre lu.** `backend/internal/contract/generation_jobs.go`, `backend/internal/db/queries/{generation_jobs,generation_tracking}.sql`, dépôts et unité de travail PostgreSQL, services de génération, boucle et maintenance du worker, composition API et worker, migrations 1 à 18, configuration et tests existants.
- **Propositions consignées.** Écrire l’outbox dans le commit du job, identifier chaque mise à disposition par une séquence, acquérir les jobs SQS par UUID et séquence, puis confirmer la réception après contrôle de l’état durable. Corriger la reprise des jobs obsolètes et l’horloge des baux avant la bascule. Conserver un chemin de retour au dépilement PostgreSQL.
- **Vérification et limites.** Migrations 1 à 18 et deux scénarios SQL reproduits sur PostgreSQL 18.3 jetable avec données de test. L’ancien job redevient réclamable après expiration et une transition utilise encore l’heure de début de transaction pour accepter un bail expiré. Empreinte de la note vérifiée. Le code applicatif, le schéma et la configuration du projet n’ont pas été modifiés dans ce lot. Les scénarios SQS et de bascule restent à exécuter après implémentation.

## 2026-12-05T19:04:10+01:00 — Rétablir PostgreSQL 18.3 dans Docker Compose

- **Auteur et motif.** Codex, agent principal. Rétablir le service local signalé en boucle de redémarrage. Le volume `course-ai_postgres_data` contenait un cluster PostgreSQL 16 au chemin des anciennes images.
- **Fichiers.** `docker-compose.yml` monte désormais `postgres18_data` sur `/var/lib/postgresql`. `README.md` décrit la reprise depuis un ancien volume. Ce journal consigne la migration locale.
- **Décision et opérations.** Copier le volume source monté en lecture seule. Démarrer la copie isolée avec `postgres:16-alpine`, exporter la seule base applicative `course_ai`, puis restaurer l’archive dans le nouveau volume PostgreSQL 18.3. La restauration conserve les objets et rôles utilisés dans cette base. Les autres bases du cluster source étaient hors du périmètre de la restauration. Le schéma Goose restauré reste en version 17.
- **Vérification.** Les 12 tables publiques ont les mêmes tailles en lignes avant et après restauration. Docker signale `healthy` avec zéro redémarrage. Une requête PostgreSQL via TCP et une connexion depuis l’hôte au port publié 5433 ont réussi.
- **Limite.** Après retrait de la copie temporaire, Docker ne répertoriait plus le volume source, ce qui a été constaté au contrôle final. Le journal d’événements consultable confirme le retrait de la copie temporaire par Codex et ne permet pas de dater ou d’expliquer la disparition du volume source. La base applicative restaurée est disponible sur `course-ai_postgres18_data`.

## 2026-12-05T23:36:16+01:00 — Clarifier les responsabilités du backend Go

- **Auteur et motif.** Codex, agent principal. Auditer les frontières du backend et retirer les abstractions redondantes signalées par l’utilisateur.
- **Décisions.** Le port transactionnel `GenerationJobStore` traite l’admission, les lectures et le remplacement des jobs. `GenerationJobExecutionStore` traite acquisition, baux, résultats et maintenance. Les capacités de réconciliation du worker sont vérifiées à la compilation. Le suivi garde sa projection et le format des reçus idempotents. Les mutations `Supersede` et `RetireAnalysis` sont passées au dépôt de jobs, dans la transaction existante.
- **Fichiers des ports.** `backend/internal/contract/{doc,errors,generation_jobs,generation_pipeline,generation_tracking,runtime,prompts}.go`. Suppression du contrat agrégé de génération inutilisé en production et du port de prompts partagé. `backend/internal/infrastructure/openai/ai_generator.go` ne demande qu’une lecture de prompt. Suppression de `backend/internal/infrastructure/prompts/assertions.go`.
- **Fichiers domaine et services.** `backend/internal/domain/{errors,generation_jobs,generation_request_aggregate,generation_request_test}.go` regroupe l’identité d’opération, l’appartenance à la tentative courante, le prompt initial et l’erreur métier de complétion déjà présente. `backend/internal/service/` branche les nouveaux ports dans les commandes, les lectures, la planification, les retries, le catalogue et l’exécuteur. Les doublons d’erreurs sentinelles sont retirés et les doubles de tests sont adaptés.
- **Fichiers des adaptateurs.** `backend/internal/infrastructure/postgres/{assertions,generation_job_repository,generation_job_repository_test,generation_tracking_repository,repositories}.go`, la boucle et les tests dans `backend/internal/infrastructure/jobs/`, les réponses et leurs tests dans `backend/internal/infrastructure/http/{dto,handlers,middlewares}/`. Les URL de génération et de questionnaire sont composées côté HTTP. Les liens, le JSON public et le mapping des erreurs métier restent compatibles.
- **Audit et limites.** `backend/docs/architecture.md` décrit les frontières, le couplage JSON du suivi, les sorties brutes conservées dans les entités et le type de service partagé par les deux exécutables. Le refactor réutilise les requêtes SQL, les migrations et le contrat OpenAPI existants.
- **Vérifications constatées.** `git diff --check`, `go test -count=1 ./...`, `go test -race ./...`, `go vet ./...`, Staticcheck v0.8.2 et `sqlc vet` passent. Staticcheck v0.8.1 présent sur le poste échoue à lire les données d’export de Go 1.27.4. Le contrôle a été relancé avec la version de CI. La suite d’intégration PostgreSQL passe après les migrations 1 à 18 sur un conteneur PostgreSQL 18.3 jetable.

## 2026-12-06T00:04:23+01:00 — Organiser le backend en domaine, application, infrastructure et livraison

- **Auteur et motif.** Codex, agent principal. Appliquer l’arborescence cible demandée et rendre les frontières exécutoires par les tests de dépendances.
- **Déplacements.** `backend/internal/contract/` vers `backend/internal/application/contract/`, `backend/internal/service/` vers `backend/internal/application/services/`, `backend/internal/infrastructure/http/` vers `backend/internal/delivery/http/`, `backend/internal/infrastructure/auth/` vers `backend/internal/infrastructure/cognito/`. Les fichiers cibles comprennent `application/contract/{authenticator,course_repository}.go` et `application/services/course_catalog.go`. Le domaine et PostgreSQL conservent leurs répertoires. Les packages transverses `config`, `db` et `shared` gardent leur emplacement.
- **Fichiers des dépendances.** Imports et déclarations Go dans les packages déplacés, les autres adaptateurs, `backend/cmd/` et `backend/tests/integration/postgres/`. `backend/tests/architecture/dependencies_test.go` vérifie les frontières des nouveaux packages et des deux exécutables.
- **Fichiers d’outillage et de documentation.** `frontend/package.json`, `.github/workflows/frontend-ci.yml`, `scripts/context-report.ps1`, `backend/{AGENTS,README}.md`, `backend/docs/architecture.md`, `docs/{README,context-bootstrap,ai-change-log}.md`, `.claude/agents/course-ai-backend.md`, `.codex/agents/{README.md,course_ai_backend.toml}`. Les audits datés gardent leurs références historiques.
- **Vérifications constatées.** Tests Go, détecteur de courses, `go vet`, Staticcheck v0.8.2, `sqlc vet` et tests d’intégration après les 18 migrations sur PostgreSQL 18.3 jetable. Le rapport contextuel trouve 29 chemins et 31 opérations. L’empreinte OpenAPI et les types du frontend générés via `npm run api:generate` correspondent aux fichiers avant le déplacement. `git diff --check` passe.

## 2026-12-06T01:36:36+01:00 — Migrer le transport des jobs vers l’outbox PostgreSQL et SQS

- **Auteur et motif.** Codex, agent principal, avec les sous-agents persistance, worker et plateforme. Implémenter le transport L2 demandé et les corrections relevées par l’audit du 5 décembre.
- **Persistance.** `backend/migrations/00019_generation_job_outbox.sql` ajoute la séquence de livraison et l’outbox, avec rattrapage des jobs éligibles. `backend/sqlc.yaml`, les sources SQL et le Go généré dans `backend/internal/db/`, ainsi que `backend/internal/infrastructure/postgres/`, implémentent les écritures atomiques, le claim par UUID et séquence, la confirmation avec jeton, la réparation et la purge. Le reaper traite les opérations obsolètes en lots bornés. Les transitions relisent l’heure PostgreSQL après acquisition des verrous. Tests dans `backend/tests/integration/postgres/generation_job_outbox_test.go`.
- **Worker et transport.** `backend/internal/application/contract/generation_delivery.go`, `backend/internal/infrastructure/jobs/{worker_pool,maintenance,sqs_worker,outbox_relay}.go` et leurs tests séparent le relais, l’acquisition et l’issue durable. Le worker acquitte après décision confirmée par PostgreSQL et renouvelle la visibilité SQS indépendamment du bail SQL. Les publications échouées réessaient avec délai borné sans supprimer l’intention. La réparation reprend la même séquence après 15 minutes pour un job toujours éligible.
- **Composition.** `backend/cmd/worker/app.go`, le SDK SQS dans `backend/internal/infrastructure/sqs/`, `backend/go.mod`, les fichiers de configuration sous `backend/internal/config/`, `backend/.env.example` et le test d’architecture branchent les deux modes. Le mode PostgreSQL reste le défaut de bascule et de retour arrière. Le mode SQS utilise une file Standard. La connexion à l’émulateur utilise son origine locale, sa CA et ses propres identifiants.
- **Démarrage et guide.** `scripts/start-sqs-worker.ps1`, `docs/context-bootstrap.md`, `backend/README.md`, `backend/docs/architecture.md` et `backend/docs/api-worker-deployment.md` décrivent le démarrage local, le provisionnement idempotent de la file et de la DLQ, la bascule et le retour arrière.
- **Vérifications effectuées.** Migrations 1 à 19 sur PostgreSQL 18.3 jetable et rattrapage sur une version 18 peuplée. `backend/tests/integration/sqs/outbox_test.go` a exercé la création, la publication, la réception, le retry durable et l’achèvement sur l’émulateur installé 1.0.1036. Le lanceur a également vérifié la redélivrance et la suppression. Les files de test ont été supprimées et l’émulateur partagé est resté disponible. La qualification porte sur le poste local. La construction isolée de l’émulateur 1.0.1046 a été arrêtée à l’étape RPM.
- **Contrôles Go et SQL.** `go test -count=1 ./...`, `go test -race ./...`, `go vet`, Staticcheck v0.8.2, `sqlc generate`, `sqlc vet` et `git diff --check` passent. La suite PostgreSQL générale et les tests ciblés couvrent aussi le rollback, les doublons, le rattrapage, les opérations obsolètes et l’expiration d’un bail pendant une attente entre deux connexions.

## 2026-12-06T18:30:01+01:00 — Ajouter le playground du chat de génération

- **Auteur et motif.** Codex, agent principal. Construire le parcours de
  génération et son questionnaire dans un même fil de discussion,
  utilisable avec les données locales ou avec l’API après connexion Cognito.
- **Décisions.** Afficher une question à la fois et conserver les réponses
  dans le dialogue. Envoyer un tour complet avec son identifiant et la
  version attendue, puis demander la validation du brief. Réutiliser la
  clé d’idempotence lors d’une nouvelle tentative de la même demande.
  Réinitialiser le fil lors d’un changement de source ou d’une nouvelle
  conversation. L’accès direct en mode mock est disponible en développement.
- **Fichiers du chat.** Dans `frontend/src/features/generation/`,
  `chat-bubble.tsx`, `generation-brief.tsx`, `generation-playground.css`,
  `generation-playground.tsx`, `questionnaire-chat.tsx`, `questionnaire.ts`,
  `generation-api.ts`, `generation-mock.ts`, `generation-transport.ts` et
  `use-generation-conversation.ts`. Les clés de requête sont dans
  `frontend/src/shared/api/query-keys.ts`. Les deux adaptateurs suivent
  le cycle de statuts et d’actions décrit par le contrat OpenAPI existant.
- **Composition et documentation.** `frontend/src/app/component-workbench.tsx`,
  `frontend/src/main.tsx` et `frontend/src/features/authentication/cognito-session.tsx`
  branchent la source et la session vérifiée. `frontend/README.md` et
  `frontend/docs/architecture.md` décrivent le démarrage et le flux.
- **Tests et limites.** `frontend/src/app/component-workbench.test.tsx`,
  `frontend/src/features/generation/questionnaire.test.ts` et
  `frontend/tests/e2e/{component-workbench,cognito-session}.spec.ts`.
  TypeScript, la garde d’architecture, ESLint, Prettier, le build Vite,
  7 tests Vitest et 9 scénarios Playwright passent sous Node.js 24. Chromium
  et axe ont vérifié l’atelier aux largeurs 390, 768 et 1440 pixels. Les
  appels HTTP et Cognito du parcours API ont été simulés dans Playwright.

## 2026-12-06T21:30:24+01:00 — Ajouter les modes d’apparence Système, Clair et Sombre

- **Auteur et motif.** Codex, agent principal. Donner un réglage d’apparence
  à l’atelier de génération et aux écrans de connexion de l’application.
- **Décisions.** Le navigateur mémorise le choix. Système est la valeur
  initiale et suit les changements de `prefers-color-scheme`. Clair et
  Sombre restent sélectionnés au rechargement. Le thème s’applique à la
  racine du document avant le rendu et laisse le fil en cours affiché.
- **Fichiers.** `frontend/src/shared/lib/theme-preference.ts` applique la
  préférence, `frontend/src/main.tsx` l’initialise et
  `frontend/src/components/ui/theme-select.tsx` fournit le sélecteur natif.
  `frontend/src/app/component-workbench.tsx` et
  `frontend/src/features/authentication/cognito-session.tsx` exposent le
  contrôle. `frontend/src/features/generation/generation-playground.css`
  décline la palette du chat. `frontend/README.md` et
  `frontend/docs/architecture.md` décrivent le réglage.
- **Vérification.** TypeScript, la garde d’architecture, ESLint, Prettier,
  le build Vite, 7 tests Vitest et 12 scénarios Playwright passent sous
  Node.js 24. `frontend/tests/e2e/component-workbench.spec.ts` couvre
  les changements du système, les choix manuels, leur restauration et
  l’accessibilité des palettes avec axe.
  `frontend/tests/e2e/cognito-session.spec.ts` vérifie la continuité avec
  l’écran de connexion simulé. La vérification navigateur utilise
  Chromium à 390, 768 et 1440 pixels.

## 2026-12-06T22:15:02+01:00 — Auditer le frontend et intégrer les primitives shadcn/ui

- **Auteur et motif.** Codex, agent principal. Auditer l’atelier React et les
  écrans Cognito, puis normaliser leurs contrôles et leurs cartes.
- **Décisions.** Importer les neuf primitives du registre officiel New York v4
  et les raccorder à l’utilitaire `cn` du dépôt. Utiliser `NativeSelect` pour
  les trois thèmes et les contrôles Radix pour les réponses simples et multiples.
  Partager les tokens clair et sombre entre les écrans. Le fil, les questions
  conditionnelles et la progression sont composés dans la fonctionnalité de génération.
- **Primitives.** `frontend/src/components/ui/` contient `alert.tsx`,
  `button.tsx`, `card.tsx`, `checkbox.tsx`, `input.tsx`, `label.tsx`,
  `native-select.tsx`, `radio-group.tsx` et `textarea.tsx`, ainsi que
  l’adaptation de `theme-select.tsx`.
  La licence MIT est publiée depuis `frontend/public/shadcn-license.txt`.
- **Intégration.** `frontend/src/app/component-workbench.tsx`,
  `frontend/src/features/authentication/cognito-session.tsx`,
  `frontend/src/features/generation/{generation-brief.tsx,generation-playground.tsx,questionnaire-chat.tsx}`
  composent les contrôles. `frontend/src/index.css` et
  `frontend/src/features/generation/generation-playground.css` centralisent
  la palette commune et les styles de dialogue. `frontend/README.md`,
  `frontend/docs/architecture.md` et `frontend/docs/ui-audit.md` décrivent le lot.
- **Vérification et limites.** TypeScript, la garde d’architecture, ESLint,
  Prettier, le build Vite, 7 tests Vitest et 12 scénarios Chromium passent.
  `frontend/tests/e2e/{component-workbench,cognito-session}.spec.ts`
  vérifie le clavier, les thèmes, les parcours mock et API simulé sur
  390, 768 et 1440 pixels. La licence publiée correspond à sa source.
  Le JavaScript final pèse 501,80 ko minifiés et 153,05 ko en gzip.
  Vite conserve son avertissement au seuil de 500 ko. Le premier essai
  avec `Select` pesait 572,31 ko minifiés.

## 2026-12-08T23:41:27+01:00 — Extraire LLMProvider du générateur de cours

- **Auteur et motif.** Codex, agent principal. Séparer la génération de cours
  de l’appel au modèle pour partager le pipeline entre OpenAI et un scénario local.
- **Décisions.** Le point de composition du worker choisit `LLM_PROVIDER`
  au démarrage et injecte le fournisseur au constructeur du générateur.
  `openai` est le mode par défaut. `mock` utilise les réponses du
  questionnaire enregistrées pour construire le brief du scénario Linux
  et produit des contenus de test. Chaque appel transmet le nom du prompt,
  les instructions, l’entrée JSON et le schéma de sortie.
- **Générateur et adaptateurs.** `backend/internal/infrastructure/courseai/`
  possède `Generator`, `LLMProvider`, les schémas, les DTO et leurs tests.
  `backend/internal/infrastructure/openai/{client,assertions,errors,json_extract,client_test,errors_test,json_extract_test}.go`
  conserve l’appel Responses API, les options strictes, le cache et le
  classement des erreurs. Les erreurs d’extraction JSON utilisent un diagnostic générique pour protéger
  le texte du modèle.
  `backend/internal/infrastructure/mockllm/provider.go` et ses quatre fichiers
  JSON fournissent les données de démonstration.
- **Configuration et documentation.** `backend/cmd/worker/app.go`,
  `backend/internal/config/{config,config_test,llm}.go` et `backend/.env.example`
  branchent les deux fournisseurs et chargent les paramètres OpenAI en mode
  OpenAI. `README.md`, `backend/{AGENTS,README}.md`,
  `backend/docs/{architecture,api-worker-deployment}.md` et
  `docs/context-bootstrap.md` documentent le démarrage et les responsabilités.
- **Tests et limites.** `backend/tests/architecture/dependencies_test.go`
  contrôle la frontière du SDK. `backend/internal/infrastructure/jobs/retry_policy_test.go`
  utilise l’erreur commune pour vérifier la relance d’un job. Le premier test
  complet a révélé l’ancien import d’OpenAI, corrigé pendant cette session.
  `backend/tests/integration/postgres/mock_llm_generation_test.go` exerce le
  scénario jusqu’à la persistance des leçons, de l’exercice et du quiz.
  `go test -count=1 ./...`, `go vet ./...`, `go test -race ./...`,
  Staticcheck v0.8.2 et `sqlc vet` passent. Un serveur HTTP local couvre les
  quatre requêtes de l’adaptateur OpenAI. Après 19 migrations Goose sur
  PostgreSQL 18.0 isolé, le test d’intégration reprend le questionnaire
  après recréation de l’exécuteur et enregistre la formation.
  Le worker démarre en mode mock et répond à `/health/ready`.
  La vérification complète du scénario utilise la file PostgreSQL.
  La compatibilité des schémas avec Bedrock dépend du modèle retenu.

## 2026-12-09T09:21:38+01:00 — Ajouter le fournisseur LLM Amazon Bedrock

- **Auteur et motif.** Codex, agent principal. Rendre Amazon Bedrock
  sélectionnable pour les quatre étapes du générateur de cours.
- **Décisions.** `LLM_PROVIDER=bedrock` sélectionne Bedrock Runtime Converse
  avec un format JSON Schema et une limite de sortie explicite. OpenAI
  reste le mode par défaut. L’ID ou l’ARN de la cible d’inférence vient de
  la configuration. Le SDK utilise la chaîne habituelle d’identifiants AWS
  du worker. La file durable gère les reprises après erreur transitoire.
- **Adaptateur.** `backend/internal/infrastructure/bedrock/{provider,analysis_schema,errors}.go`
  traduit les requêtes, normalise les chaînes nullables et vérifie les bornes
  du schéma d’analyse. Il classe les échecs et journalise des métadonnées
  d’inférence sans inclure les prompts, les réponses ni les corps d’erreur.
  `backend/go.mod` et `backend/go.sum` ajoutent Bedrock Runtime v1.64.3
  et Eventstream v1.7.29 avec les versions AWS SDK existantes.
- **Composition et usage local.** `backend/cmd/worker/app.go`,
  `backend/internal/config/{config,llm}.go` et `backend/.env.example`
  chargent le fournisseur au démarrage. `scripts/start-sqs-worker.ps1`
  utilise les identifiants de l’émulateur pendant la préparation des files,
  puis restitue le profil AWS normal au worker. SQS lit ses identifiants
  locaux directement depuis le fichier dédié.
- **Documentation.** `README.md`, `backend/{README,AGENTS}.md`,
  `backend/docs/{architecture,api-worker-deployment}.md` et
  `docs/context-bootstrap.md` décrivent le fournisseur, ses paramètres
  et les accès IAM attendus.
- **Vérification et limites.** Les tests dans
  `backend/internal/infrastructure/bedrock/{provider,errors}_test.go`,
  `backend/internal/config/config_test.go` et
  `backend/tests/architecture/dependencies_test.go` couvrent les échanges
  Converse simulés, les schémas, les erreurs, le chargement de la configuration
  et la frontière API/worker. Les builds des deux exécutables, les tests Go,
  la suite avec le détecteur de courses, `go vet`, Staticcheck v0.8.2
  et `sqlc vet` passent. Après les 19 migrations Goose sur PostgreSQL 18
  isolé, le worker Bedrock répond à `/health/ready` et les tests PostgreSQL
  passent. Le lanceur SQS est vérifié avec des commandes simulées, avec
  Docker indisponible pour le test d’intégration de l’émulateur.
  Une invocation AWS réelle reste à vérifier avec le modèle, la région et
  le rôle retenus.


## 2026-12-09T20:03:21+01:00 — Instrumenter le backend avec OpenTelemetry

- **Auteur et motif.** Codex, agent principal. Instrumenter le backend pour
  suivre une requête et ses traitements asynchrones, y compris les reprises.
- **SDK et configuration.** `backend/internal/infrastructure/observability/`,
  `backend/internal/config/{config,config_test,telemetry}.go`,
  `backend/internal/shared/diagnostic/error.go`, `backend/cmd/{api,worker}/`,
  `backend/{go.mod,go.sum,.env.example}` initialisent les providers Go et les
  exporteurs OTLP HTTP par lots. L’activation est explicite et les budgets
  d’export et d’arrêt sont bornés. Les ressources distinguent API, worker,
  environnement, version et instance. Les logs `slog` partent sur un seul
  canal par profil. Les champs privés et les erreurs brutes sont filtrés.
- **Instrumentation.** `backend/internal/delivery/http/{router.go,middlewares/,handlers/generation.go}`,
  `backend/internal/infrastructure/cognito/`, `backend/internal/db/{db,telemetry}.go`
  et `backend/internal/infrastructure/postgres/repositories.go` couvrent
  routes Gin, codes d’admission, identité, JWKS, pool, requêtes nommées et
  transactions. La sonde readiness vérifie les relations utilisées et le
  schéma requis. Les requêtes SQL, paramètres, jetons et IDs propriétaires
  restent hors des signaux. Le contexte HTTP externe devient un lien et
  le serveur choisit son échantillonnage.
- **Corrélation durable.** `backend/migrations/00020_generation_job_trace_context.sql`,
  `backend/sqlc.yaml`, `backend/internal/db/{queries,sqlc}/`,
  `backend/internal/application/contract/generation_{jobs,delivery}.go`,
  `backend/internal/infrastructure/postgres/generation_job_{repository,outbox}.go`,
  `backend/internal/shared/pointer/pointer.go` conservent le `traceparent`
  nullable à l’insertion du job. Le pipeline `backend/internal/infrastructure/{jobs,sqs}/`
  lie l’origine, la publication outbox et les tentatives. Le contexte SQS
  passe dans un attribut. Les messages anciens restent compatibles. Les
  métriques mesurent backlog, âge, tentatives, livraison et ACK. Les jauges
  de files reflètent un état PostgreSQL global et requièrent une agrégation
  `max` par environnement, file et état. Les nouveaux échecs de jobs
  persistent un résumé expurgé.
- **Inférence.** `backend/internal/infrastructure/{inference,courseai,openai,bedrock}/`
  instrumente les fournisseurs et la validation des réponses structurées.
  Les compteurs de tokens utilisent les usages rapportés par le fournisseur.
  Les prompts et les sorties d’inférence restent hors des signaux.
- **Usage et déploiement.** `docker-compose.yml` et
  `backend/observability/collector.local.yaml` ajoutent un collecteur local
  facultatif. `backend/{AGENTS,README}.md` et
  `backend/docs/{observability,architecture,api-worker-deployment}.md`
  documentent le démarrage, la destination CloudWatch et l’ordre de
  migration. Arrêter les anciens binaires avant le changement de projection
  SQL de la migration `00020`.
- **Vérifications.** Builds API et worker, tests Go et détecteur de courses,
  `go vet`, Staticcheck v0.8.2, `sqlc vet` et configuration Compose validés.
  Les tests vérifient les trois signaux OTLP décodés, la corrélation des
  logs, la redaction, les attributs SQS et les spans de tentative. Migrations
  Goose jusqu’à `00020`, aller-retour `00019/00020` et tests d’intégration
  sur PostgreSQL 18 isolé validés, incluant Gin, outbox, relance et polling
  PostgreSQL. Le binaire officiel Collector v0.166.0 valide la configuration.
  Le worker compilé refuse le schéma 19 et reste prêt sur le schéma 20
  pendant une panne OTLP. `govulncheck` ne signale aucune vulnérabilité.
- **Limites.** Tests de transport SQS sur client simulé. Docker Desktop
  indisponible pour le test de l’émulateur en direct. Les exports CloudWatch
  seront vérifiés lors du raccordement du collecteur sur ECS.

## 2026-12-10T19:22:43+01:00 — Documenter le quiz de spécification et le TargetBrief

- **Auteur et motif.** Codex, agent principal. Documenter le métier en place
  avant la refonte du questionnaire de spécification et du brief de formation.
- **Document créé.** `Project/Course-Ai/Technical/Rapport métier - Quiz de spécification et TargetBrief.md`
  dans le vault Obsidian. La note décrit les entités, les versions, les
  décisions du modèle, la validation Go, le contrat HTTP, le chat, les
  données persistées, les quotas et la configuration API et worker.
- **Choix et constats.** La note décrit le code du checkout
  `refactor/aws-cloud-native-migration` avec son diff local. Elle documente
  l’écart entre le mock TypeScript et les interactions autorisées par le
  domaine, la portée de la confirmation et les copies JSONB conservées
  après la purge des sorties brutes. Le lot porte sur la documentation.
- **Vérifications.** Tests Go ciblés sur domaine, configuration, services,
  génération structurée et HTTP, puis quatre tests Vitest du questionnaire
  et de l’atelier. La note a été relue dans Obsidian et vérifiée sur disque.
  Les intégrations PostgreSQL et les fournisseurs distants figurent parmi
  les références de vérification du rapport.

## 2026-12-13T23:55:45+01:00 — Actualiser le bootstrap Spring Boot et Go

- **Auteur et motif.** Codex, agent principal. Rendre la reprise du dépôt
  lisible après le déplacement du module Go et l’initialisation Spring Boot.
- **Documentation.** `AGENTS.md`, `README.md`, `backend/{AGENTS,README}.md`,
  `backend-legacy/{AGENTS,README}.md`, `docs/{README,context-bootstrap,cloud-native-baseline}.md`,
  `frontend/{AGENTS,README}.md` et `frontend/docs/architecture.md` indiquent
  le rôle de chaque dossier, les commandes de démarrage et le statut des
  contrats. Le module Go actuel reste la référence de parité HTTP et métier.
- **Décisions.** Le guide distingue le squelette Spring Boot de la cible et
  identifie les chemins hérités dans la CI, la génération OpenAPI frontend,
  le lanceur SQS et le profil OTLP. L’intégration du schéma commun et de la
  télémétrie Java relève des lots de portage.
- **Bootstrap.** `scripts/context-report.ps1` lit le POM de `backend/api`
  et l’inventaire réel sous `backend-legacy`. Il localise le contrat OpenAPI
  et vérifie les points d’entrée de la documentation.
- **Vérifications.** Rapport PowerShell exécuté, liens locaux de 12 documents
  contrôlés et `git diff --check` effectué. Le Maven Wrapper a échoué à
  créer son répertoire de cache dans le bac à sable. La compilation Java
  reste à confirmer dans un environnement Maven opérationnel.

## 2026-12-14T00:09:41+01:00 — Créer les packages Spring Boot par fonctionnalité

- **Auteur et motif.** Codex, agent principal. Préparer l’arborescence Java
  demandée en Package by Feature.
- **Chemins et décisions.** Sous `backend/api/src/main/java/com/courseai/api/`,
  le catalogue (`catalog`), la génération et son questionnaire (`generation`)
  et le suivi de l’apprenant (`learning`) possèdent chacun des sous-packages
  `web`, `application`, `domain` et `persistence`. `identity` regroupe
  `web` et `security` pour la session et Cognito. `configuration` accueille
  la configuration Spring transversale. Les feuilles portent des marqueurs
  `.gitkeep` vides pour conserver les dossiers dans Git.
- **Vérifications.** Les 15 feuilles et leurs marqueurs ont été contrôlés,
  ainsi que leurs règles Git. Les empreintes de tous les fichiers Java
  existants sont identiques avant et après la création de l’arborescence.

## 2026-12-14T00:20:10+01:00 — Suspendre la CI automatique et retirer Vercel

- **Auteur et motif.** Codex, agent principal. Suspendre les déclenchements
  automatiques pendant le portage Java et retirer Vercel du projet actif.
- **CI/CD.** `.github/workflows/{backend-ci,frontend-ci}.yml` utilisent
  uniquement `workflow_dispatch` et conservent leurs jobs de vérification
  et de build. L’inventaire GitHub du dépôt comprend ces deux workflows
  de CI. `backend/README.md` décrit la pause.
- **Retrait de Vercel.** Suppression de `frontend/docs/vercel-deployment.md`
  et de l’entrée dédiée dans `frontend/.gitignore`. Les profils plateforme
  `.codex/agents/course_ai_platform.toml` et `.claude/agents/course-ai-platform.md`
  renvoient au guide backend. `frontend/docs/architecture.md` et
  `README.md` orientent vers les guides actuels. `docs/site-refactor-release.md`
  et `frontend/docs/application-hardening.md` portent un repère historique.
- **Vérifications.** Les workflows YAML ont été comparés à HEAD pour vérifier
  le déclenchement manuel et la conservation des jobs. Le profil TOML et
  ses liens ont été contrôlés. Les mentions restantes concernent les
  archives. La prise d’effet GitHub dépend de la publication des changements.

## 2026-12-14T00:23:35+01:00 — Retirer Railway du projet actif

- **Auteur et motif.** Codex, agent principal. Retirer Railway du projet
  actif pendant la migration de l’API.
- **Documentation.** `backend-legacy/docs/api-worker-deployment.md` et
  `backend-legacy/README.md` décrivent les conteneurs API et worker, leurs
  sondes et la tâche de migration en termes indépendants de l’hébergeur.
  Les mentions de Railway dans les rapports datés documentent la situation
  historique.
- **Configuration.** `backend-legacy/.env.example` et
  `backend-legacy/internal/config/config_test.go` décrivent le repli générique
  vers `PORT`. Le test conserve les assertions de priorité de `HTTP_ADDR`
  et `WORKER_HEALTH_ADDR`.
- **Vérifications.** `go test -count=1 ./internal/config` a réussi depuis
  `backend-legacy/`. Le format du test et le diff ont été contrôlés.
  Le dépôt contient des mentions historiques et les deux workflows GitHub
  restent à déclenchement manuel.

## 2026-12-14T00:35:15+01:00 — Regrouper le Compose Spring et répartir la configuration locale

- **Auteur et motif.** Codex, agent principal. Regrouper le Compose dans
  le module Spring et répartir la configuration locale par service pendant
  le portage du backend.
- **Configuration.** Transféré et vérifié les 33 paramètres locaux dans
  `backend/api/.env`, `backend/workers/.env` et `backend/infrastructure/.env`.
  Les fichiers locaux sont ignorés par Git. Les trois `.env.example`
  reprennent les paramètres de l’API, du worker et de l’infrastructure.
  Supprimé `.env`, `.env.example`, `backend-legacy/.env` et
  `backend-legacy/.env.example` après vérification des valeurs et des modèles.
- **Compose et données.** Fusionné `docker-compose.yml` dans
  `backend/api/compose.yaml`, puis supprimé le fichier racine. Conservé
  PostgreSQL 18.3, le port publié, les identifiants et le volume
  `course-ai_postgres18_data`. Raccordé le collecteur Go et rendu optionnels
  les profils du collecteur et de Grafana LGTM.
- **Raccordements.** `backend/api/src/main/resources/application.properties`
  charge le fichier API et transmet le fichier infrastructure à Compose.
  Le cycle de vie `start-only` laisse PostgreSQL accessible au worker quand
  Spring s’arrête. Flyway est désactivé pendant que Goose gère le schéma.
  `backend-legacy/internal/config/config.go` sélectionne le fichier par
  service et accepte `COURSE_AI_ENV_FILE`. Les cas de priorité et de repli
  sont couverts dans `backend-legacy/internal/config/config_test.go`.
  `scripts/start-sqs-worker.ps1` pointe vers le module Go actuel et le
  fichier du worker.
- **Documentation.** Actualisé `backend/README.md`,
  `backend-legacy/README.md`, `backend-legacy/docs/api-worker-deployment.md`,
  `backend-legacy/docs/observability.md`, `docs/context-bootstrap.md` et
  `scripts/context-report.ps1`.
- **Vérifications et limites.** Comparé les rendus Compose avant et après
  la migration, validé le rendu avec les deux profils, l’exclusion Git des
  `.env`, les chemins documentés et la syntaxe du lanceur PowerShell.
  `go test -count=1 ./internal/config` et `go vet ./internal/config` ont
  réussi. Le moteur Docker Desktop était indisponible pour vérifier le
  démarrage de PostgreSQL et de Spring.
  La suite Go complète a été interrompue après une attente sans sortie.

## 2026-12-14T01:00:24+01:00 — Migrer le worker Go dans backend/workers

- **Auteur et motif.** Codex, agent principal. Déplacer le worker Go dans
  le backend cible et retirer sa copie de `backend-legacy/` pendant le
  portage de l’API vers Spring.
- **Décision d’architecture.** `backend/workers/` conserve le chemin de
  module Go existant et reçoit `cmd/worker`, le domaine, les ports, les
  services, la persistance PostgreSQL/sqlc, la configuration, les adaptateurs
  de jobs, SQS, IA et OTLP, les prompts et leurs tests. Déplacé le code
  source sans dupliquer les invariants. `backend-legacy/` garde l’API HTTP,
  OpenAPI, Cognito et son test HTTP d’intégration. Son module Go utilise
  un remplacement local vers `../backend/workers` pour les packages partagés.
- **Schéma et collecte.** Déplacé les vingt migrations existantes et la
  configuration du collecteur dans `backend/infrastructure/`. Mis à jour
  `backend/workers/sqlc.yaml` et le montage dans `backend/api/compose.yaml`.
  Le contenu SQL et les fichiers générés sont conservés.
- **Démarrage et livraison.** `scripts/start-sqs-worker.ps1` et le chargement
  de `.env` pointent vers le module worker. Ajouté `backend/workers/Dockerfile`
  et `Makefile`. Adapté `backend-legacy/Dockerfile`, son filtre de contexte
  et son `makefile` au rôle API et Goose. `.github/workflows/backend-ci.yml`
  vérifie les deux modules et leurs images à déclenchement manuel.
- **Documentation.** Actualisé `AGENTS.md`, `README.md`, `backend/AGENTS.md`,
  `backend/README.md`, `backend/workers/README.md`, les guides du legacy,
  `docs/README.md`, `docs/context-bootstrap.md` et `scripts/context-report.ps1`.
- **Vérifications.** Suites unitaires et `go vet` des deux modules, règles
  d’architecture, `sqlc vet` et régénération à l’identique des 14 fichiers
  sqlc. Validation du Compose, du workflow manuel, du lanceur PowerShell
  et de l’exclusion Git des trois `.env`.
  Les deux exécutables Go compilent. Le détecteur de courses du worker
  passe sur son démarrage et ses adaptateurs jobs et SQS. Les tests SQS
  compilent avec le tag d’intégration.
  Les 20 migrations s’appliquent sur PostgreSQL 18.0 dans une base
  temporaire et la suite d’intégration PostgreSQL du worker passe après
  relance dans un répertoire temporaire hors de OneDrive.
  Le moteur Docker est indisponible pour les builds d’images et le parcours
  SQS émulé de bout en bout reste à vérifier.
  Staticcheck v0.8.2 a validé les deux modules. Le test HTTP de transition
  réutilise l’horloge système et le helper d’outbox désormais partagé dans
  `backend/workers/tests/testkit/outbox.go`. Les deux suites d’intégration
  PostgreSQL passent après cet ajustement de
  `backend-legacy/tests/integration/postgres/telemetry_test.go` et
  `backend/workers/tests/integration/postgres/generation_job_outbox_test.go`.
  Le serveur PostgreSQL temporaire a été arrêté et son répertoire supprimé.

## 2026-12-14T19:35:04+01:00 — Séparer le métier de l’API Go et du worker

- **Auteur et motif.** Codex, agent principal. Rendre à l’API Go de
  transition le métier propre aux interactions utilisateur et limiter
  le service du worker à l’exécution des jobs.
- **Propriété des cas d’usage.** `backend-legacy/internal/application/contract/`
  et `backend-legacy/internal/application/services/` contiennent les ports
  d’identité, le catalogue, les commandes, les lectures et le retry demandé
  par l’utilisateur. `backend-legacy/internal/domain/progress/` porte la
  complétion des leçons et la progression. Actualisé le câblage dans
  `backend-legacy/cmd/api/app.go` et les handlers, DTO et adaptateurs concernés.
- **Génération partagée.** Le modèle persistant et ses invariants de
  génération restent dans `backend/workers/internal/domain/`. La politique
  commune de capacité et d’idempotence est dans
  `backend/workers/internal/application/jobqueue/enqueue.go`. Le worker
  conserve son exécuteur et le contrôle de tentative et de bail. Le schéma
  SQL et le contrat HTTP restent identiques.
- **Tests et documentation.** Les tests qui déclenchent un cas d’usage
  de l’API et exécutent un job Go passent désormais par les deux services
  sous `backend-legacy/internal/application/services/` et
  `backend-legacy/tests/integration/`. Les tests des adaptateurs et les tests
  unitaires de normalisation et de dispatch restent côté worker.
  `backend/workers/tests/architecture/dependencies_test.go` vérifie les
  frontières. Actualisé les consignes, le bootstrap et les guides des deux modules.
- **Vérifications et limites.** Depuis chaque module,
  `go test -count=1 -tags=integration -timeout=5m ./...` a réussi
  avec les 20 migrations appliquées à un PostgreSQL temporaire. Cela
  couvre les suites unitaires, les frontières d’architecture, l’admission
  API, la génération mock, l’outbox et la reprise. Le serveur de test a
  été arrêté et son répertoire supprimé. Le test d’intégration de
  `backend/workers/tests/integration/sqs/outbox_test.go` crée désormais
  ses fixtures via PostgreSQL et compile avec ce tag. Son exécution avec
  un émulateur SQS, Staticcheck et le détecteur de courses restent à vérifier
  pour ce lot. `git diff --check` a réussi.

## 2026-12-15T16:14:23+01:00 — Séparer les profils de configuration Spring Boot

- **Auteur et motif.** Codex, agent principal. Séparer la configuration
  Spring locale, de test et de production et résoudre le conflit entre les
  fichiers YAML et Properties présents à la même adresse.
- **Configuration.** Consolidé les réglages communs dans
  `backend/api/src/main/resources/application.yaml` et supprimé
  `application.properties` dans ce dossier. Le profil `application-dev.yaml`
  charge le `.env` local et pilote Compose uniquement au démarrage.
  `application-test.yaml` désactive les exports de télémétrie.
  `application-prod.yaml` utilise les valeurs d’environnement JDBC, Cognito
  et CORS, limite Actuator à la santé, désactive Swagger/OpenAPI et fixe
  l’échantillonnage de départ à 10 %. Hibernate valide le schéma et Goose
  demeure le moteur de migration du schéma commun.
- **Tests et démarrage local.** Activé `test` dans
  `backend/api/src/test/java/com/courseai/api/ApiApplicationTests.java`.
  `backend/api/src/test/java/com/courseai/api/TestcontainersConfiguration.java`
  fixe PostgreSQL 18.3 et réserve LGTM au lanceur de développement.
  Corrigé `backend/api/compose.yaml` pour déclarer `postgres18_data`, volume
  référencé par le service PostgreSQL, et épinglé son image à 18.3.
  Ajouté les choix et la commande de démarrage à `backend/README.md`.
- **Vérifications et limites.** Spring Boot 4.2 a chargé les quatre
  configurations avec des valeurs factices et vérifié la portée du `.env`,
  la liste CORS, les exports de test et les réglages de production.
  `docker compose config --quiet` et la compilation Maven `test-compile`
  avec Java 25 ont réussi. L’exécution de `mvn test` s’est arrêtée sur une
  dépendance Surefire absente du cache. Le moteur Docker était indisponible
  pour lancer PostgreSQL avec Compose ou Testcontainers.

## 2026-12-15T16:29:58+01:00 — Utiliser postgres:latest

- **Auteur et motif.** Codex, agent principal. Utiliser le tag
  `postgres:latest` à la demande du mainteneur.
- **Fichiers.** `backend/api/compose.yaml`,
  `backend/api/src/test/java/com/courseai/api/TestcontainersConfiguration.java`
  et `.github/workflows/backend-ci.yml` utilisent ce tag. Les références du
  guide `backend/README.md` ont été mises à jour.
- **Décision.** Le nom `course-ai_postgres18_data` et le point de montage
  `/var/lib/postgresql` conservent le rattachement au volume existant.
- **Vérifications et limites.** Le rendu de Compose confirme le tag et le
  volume. Le YAML de la CI conserve son déclenchement manuel et
  `mvn test-compile` réussit. La vérification a porté sur la configuration et
  la compilation, sans démarrage ou remplacement du conteneur PostgreSQL.

## 2026-12-15T16:36:47+01:00 — Rétablir le volume PostgreSQL course-ai_postgres_data

- **Auteur et motif.** Codex, agent principal. Utiliser
  `course-ai_postgres_data` comme volume local à la demande du mainteneur.
- **Configuration.** `backend/api/compose.yaml` déclare `postgres_data`
  et le monte sur `/var/lib/postgresql`. `backend/README.md` indique
  `course-ai_postgres_data` comme nom Docker.
- **Vérifications.** `docker compose config` confirme le nouveau volume.
  Docker Desktop a été démarré. Le moteur confirme que `course-ai-postgres`
  tourne encore sur `course-ai_postgres18_data` et que le nouveau volume
  sera créé lors de la recréation du service.
- **Limite.** Docker refuse la suppression d’un volume utilisé.
  L’approbation automatique a bloqué la recréation du conteneur actif
  sans autorisation explicite de l’interrompre. L’ancien volume est
  toujours présent.

## 2026-12-15T16:55:05+01:00 — Planifier la configuration et la sécurité de l’API Java

- **Auteur et motif.** Codex, agent principal. Préparer l’implémentation
  de la configuration et de la sécurité de l’API Java pour le portage
  de Course AI.
- **Livrable.** Sept notes dans le dossier du vault
  `Project/Course-Ai/Technical/API Java - Configuration et sécurité/`,
  de l’index aux critères de production. Les notes décrivent les fichiers,
  extraits Java, héritages des profils, dépendances, cas de recette et
  prérequis AWS.
- **Choix proposés.** Configuration typée et validée, Spring Security
  Resource Server pour Cognito, dérivation de `OwnerId` compatible Go,
  filtres propriétaires en base et parité du contrat HTTP. Le premier
  incrément associe configuration et `GET /api/session`.
- **Vérifications.** Comparé le plan aux profils Spring, au routeur et au
  contrôle de propriété Go, au client React et au plan cloud existant.
  Contrôlé les 13 wikiliens, les 16 liens vers le projet et les empreintes
  des sept fichiers copiés. Ce lot livre des décisions proposées et
  documente les tests à réaliser pendant l’implémentation.

## 2026-12-15T19:35:29+01:00 — Acter l’autorité de Spring et le retour des résultats via SQS

- **Auteur et motif.** Codex, agent principal. Intégrer la décision du
  mainteneur de retirer Goose et de donner à l’API Java l’autorité métier
  et la propriété du schéma PostgreSQL.
- **Décision consignée.** Le module Spring porte Flyway, l’état en base,
  les décisions de génération et l’orchestration. Le worker Go reçoit les
  commandes et retourne ses résultats via deux files SQS, avec outbox et
  inbox transactionnelles côté Java. La cible retire l’accès PostgreSQL
  du worker et l’outillage Goose du projet actif.
- **Notes mises à jour.** Sept notes dans
  `Project/Course-Ai/Technical/API Java - Configuration et sécurité/` dans
  le vault. Ajout de `07 - Flux SQS entre Spring et les workers.md` et
  `08 - Reprise du schéma par Flyway et retrait de Goose.md`, avec les
  fichiers à créer, la reprise des données et la recette de bascule.
- **Vérifications.** Neuf fichiers et 15 wikiliens contrôlés. Empreintes
  des notes finales confirmées dans le vault. Cette entrée documente une
  mise à jour du plan et la recette à exécuter au lot d’implémentation.

## 2026-12-15T20:59:34+01:00 — Raccorder les profils Spring et sécuriser la session

- **Auteur et motif.** Codex, agent principal. Appliquer les corrections
  relevées dans la comparaison des profils Spring et des fichiers dotenv.
- **Identité et HTTP.** Dans `backend/api/pom.xml`, prévoir le Resource
  Server et le processeur de configuration Maven. Dans
  `backend/api/src/main/java/com/courseai/api/identity/`, vérifier les
  jetons d’accès Cognito, conserver l’identifiant propriétaire du Go,
  appliquer les origines CORS et exposer `GET /api/session`. Dans
  `common/http/RequestBodyLimit.java` sous le même package racine, borner
  les corps MVC et renvoyer le code `payload_too_large` en HTTP 413.
- **Configuration.** Modifier les quatre `application*.yaml`,
  `backend/api/.env.example` et ajouter
  `backend/api/src/main/java/com/courseai/api/configuration/GenerationProperties.java`.
  Lier les délais HTTP pris en charge par Spring, les réglages OTLP locaux,
  les quotas et les deux URL SQS. L’activation de profil se fait hors du
  dotenv local. La vérification du fichier local a confirmé ce point.
- **Schéma.** Ajouter 20 versions Flyway dans
  `backend/api/src/main/resources/db/migration/` à partir des sections Up
  existantes. Activer Flyway en dev et test, laisser sa mise en service
  explicite en production et garder la baseline automatique désactivée.
  Actualiser `backend/README.md` et `backend/AGENTS.md` pour séparer les
  bases du portage Java et du parcours Go de transition.
- **Vérifications.** `mvn test-compile` réussi. Exécuter directement les
  quatre cas de `CognitoJwtConfigurationTests.java` et
  `RequestBodyLimitTests.java`, le cache Maven local étant incomplet pour
  Surefire. Démarrer Spring avec des jetons simulés et PostgreSQL 18.0
  temporaire. Vérifier la session, les réponses 401 et 503, les en-têtes
  Authorization dupliqués, CORS, la santé et l’application suivie de la
  validation des 20 migrations. Comparer les 20 fichiers SQL aux sections
  Up et arrêter la base temporaire.
- **Suite du portage.** Relier la configuration génération aux cas
  d’usage et au transport SQS, puis retirer le parcours Goose avec le Go
  de transition. La connexion à Cognito AWS, la restauration d’une base
  existante et la réception des signaux par un collecteur OTLP restent à
  tester.

## 2026-12-17T01:25:28+01:00 — Porter l’API métier dans Spring Boot

- **Auteur et motif.** Codex, agent principal. Terminer le portage des routes
  Course AI, donner à Spring l’autorité sur l’état PostgreSQL et raccorder
  les réponses du worker Go à Java.
- **API.** Ajouter les contrôleurs, services et repositories par feature dans
  `backend/api/src/main/java/com/courseai/api/catalog/` et `generation/`.
  Le catalogue, la progression, les commandes de génération, les questions,
  la confirmation du brief, le suivi, l’historique et les relances utilisent
  le contrat conservé dans `backend/api/src/main/resources/static/openapi.json`.
  Les repositories emploient `JdbcClient` pour les requêtes PostgreSQL,
  notamment les projections JSONB et les verrous transactionnels. Ajouter
  la gestion HTTP dans `common/http/` et adapter `identity/security/`.
- **Asynchrone.** Ajouter la migration `V021__worker_result_inbox.sql` et
  les composants `DispatchRepository`, `GenerationExecution`,
  `SqsGenerationConfiguration` et `SqsGenerationTransport`. Java publie
  les commandes de l’outbox et acquitte les résultats après commit.
  La clé inbox réunit le job et son numéro de livraison. Les transitions et
  jobs dérivés sont appliqués dans la transaction du résultat valide.
  Le binaire Go `backend/workers/cmd/worker/` utilise désormais
  `internal/infrastructure/sqs/result_worker.go` et la configuration dédiée
  au calcul. Il conserve les trois fournisseurs et propage `traceparent`.
- **Bascule locale.** Retirer `backend-legacy/` et les 20 anciens scripts
  Goose de `backend/infrastructure/migrations/`. Avant déplacement,
  vérifier l’identité du contrat OpenAPI et la correspondance des sections
  Up avec Flyway. La copie de récupération est dans le répertoire de
  travail Codex hors dépôt `course-ai-retired-2026-12-17`. Les adaptateurs
  Go historiques utilisés par les tests de compatibilité restent en place.
  Leur schéma sqlc vient désormais de Flyway.
- **Raccordements.** Mettre à jour `backend/api/pom.xml`, les profils et
  modèles dotenv, `scripts/start-sqs-worker.ps1`,
  `scripts/context-report.ps1`, la CI manuelle dans
  `.github/workflows/backend-ci.yml`, la génération des types React et
  les guides `README.md`, `AGENTS.md`, `backend/`, `frontend/` et
  `docs/context-bootstrap.md`.
- **Vérifications.** Première suite Java exécutée hors du chemin OneDrive
  avec compilateur forké. Sept tests réussis, dont le flux métier et le
  rejet d’un résultat dépassé, sur `postgres:latest` isolé. Flyway a
  appliqué les 21 migrations et averti que PostgreSQL 19 dépasse sa dernière
  version vérifiée. Le typecheck React passe après régénération du contrat.
  L’émulateur local isolé est démarré pour la recette interlangage.

## 2026-12-17T01:39:46+01:00 — Vérifier la recette SQS Java et Go

- **Auteur et motif.** Codex, agent principal. La recette de l’émulateur
  a révélé qu’un résultat Go réussi pouvait omettre `retryable`, alors que
  le record Java utilisait un type primitif.
- **Correction.** Le résultat Java accepte l’absence de ce champ dans
  `generation/GenerationModels.java` et
  `generation/GenerationExecution.java`. L’adaptateur Go
  `internal/infrastructure/sqs/result_worker.go` émet désormais le booléen
  explicitement. `WorkerResultJsonTests.java` couvre les anciens messages
  qui l’omettaient.
- **Vérifications.** Vérifier les 31 opérations OpenAPI contre les
  annotations MVC. Suite Java de huit tests réussie, dont le contrôle
  de propriétaire par le contrôleur. Test de désérialisation réussi
  après correction. La recette Java–SQS–Go réussit sur deux files Standard
  de l’émulateur et une base `postgres:latest` isolée, avec le fournisseur
  Go simulé. Elle parcourt les réponses au questionnaire, la confirmation
  du brief, les plans et les contenus puis la lecture du résultat complet.
  `go test ./...`, `sqlc vet`, le typecheck frontend et les sept tests
  Vitest en mode threads réussissent.
- **Limites.** La recette a utilisé des identités de test, un fournisseur LLM
  simulé et des bases jetables. Une restauration des données existantes,
  Cognito réel et la recette SQS en AWS restent à vérifier à la bascule.

## 2026-12-18T15:48:04+01:00 — Structurer le frontend par feature

- **Auteur et motif.** Codex, agent principal. Préparer la reconstruction
  progressive du frontend par fonctionnalité et conserver le playground
  de génération comme atelier de validation locale.
- **Décisions.** Chaque feature utilise les couches `model`, `api`, `hooks`
  et `components`, avec une direction de dépendance explicite. Les features
  `authentication`, `generation`, `catalog`, `course-reader`, `quiz` et
  `progress` sont créées sous `frontend/src/features/`. Vingt `.gitkeep`
  conservent les couches encore vides. Le questionnaire de spécification
  appartient à `generation`, le quiz pédagogique à `quiz`.
- **Fichiers.** Réorganisation de `frontend/src/features/authentication/`
  avec séparation des modèles, du transport et des hooks de session.
  Déplacement des onze fichiers de génération dans
  `frontend/src/playgrounds/generation/` à l'identique, et de l'atelier
  `component-workbench.tsx` et son test dans `frontend/src/playgrounds/`
  avec adaptation des imports. Ajout du registre de routes
  `frontend/src/app/router.ts`, des écrans `frontend/src/routes/`, du
  prédicat local et de son test `frontend/src/shared/lib/local-development*`,
  de `frontend/src/vite-env.d.ts` et adaptation de `frontend/src/main.tsx`
  et `frontend/vite.config.ts`. Renforcement de la garde de couches dans
  `frontend/eslint/architecture.mjs` et ses tests. Adaptation des scénarios
  `frontend/tests/e2e/`. Documentation dans `frontend/AGENTS.md`,
  `frontend/README.md` et `frontend/docs/architecture.md`.
- **Routage.** TanStack Router compose `/`, `/callback` et `/logout`.
  `/playground` est chargé dynamiquement sur le serveur Vite de développement
  et seulement sur un hôte loopback. La racine locale redirige vers cet atelier
  en conservant la query string. Les retours de session Cognito restent
  pris en charge. Le produit dispose d'un accueil minimal connecté.
- **Vérifications.** TypeScript, build Vite, Prettier, ESLint et les cinq
  tests de la garde d'architecture réussissent. Huit tests Vitest réussissent.
  Les quinze scénarios Playwright mobile, tablette et desktop réussissent
  avec Chrome installé, dont connexion OIDC simulée, chat mock, thèmes
  et routage. Comparaison des blobs Git des onze fichiers de génération
  réussie. Le bundle de production omet le playground, et une recette
  navigateur en preview confirme la page introuvable à `/playground`.
- **Limites.** La session Playwright a été arrêtée après les quinze succès
  affichés car la fermeture des serveurs de test sous Windows restait bloquée.
  La configuration Chrome temporaire a été supprimée. Les tests emploient
  un Cognito et des réponses HTTP simulés. Les cinq features métier restent
  à renseigner lors des prochaines implémentations.

## 2026-12-18T19:27:54+01:00 — Injecter l'horloge de validation Cognito

- **Auteur et motif.** Codex, agent principal. Rendre la validation temporelle
  des jetons déterministe en test et éviter de recréer le convertisseur
  d'autorités à chaque authentification.
- **Décisions et fichiers.** Dans
  `backend/api/src/main/java/com/courseai/api/identity/security/CognitoJwtConfiguration.java`,
  déclarer un bean `Clock.systemUTC()`, l'injecter dans le décodeur puis
  l'utiliser pour le contrôle de `iat` et le `JwtTimestampValidator`.
  Partager une instance privée `static final` de `JwtGrantedAuthoritiesConverter`.
  Dans `backend/api/src/test/java/com/courseai/api/identity/security/CognitoJwtConfigurationTests.java`,
  utiliser `Clock.fixed` et vérifier la limite de tolérance de 15 secondes
  ainsi que l'indépendance des autorités de deux authentifications successives.
- **Vérifications.** Compilation Java 25 et quatre tests Cognito réussis
  avec Maven 3.10.3 hors ligne dans une copie isolée des sources. Le wrapper
  était bloqué par les permissions d'écriture du cache Maven. Vérification
  ciblée sur la configuration JWT, sans connexion à un User Pool réel.

## 2026-12-19T10:48:08+01:00 — Remplacer RestTemplate pour les clés Cognito

- **Auteur et motif.** Codex, agent principal. Retirer le client Spring
  déprécié de la récupération JWKS Cognito.
- **Décisions et fichiers.** Dans
  `backend/api/src/main/java/com/courseai/api/identity/security/CognitoJwtConfiguration.java`,
  construire le `JWKSource` avec `JWKSourceBuilder` et un
  `DefaultResourceRetriever` Nimbus, configuré avec les timeouts de
  connexion et de lecture existants de cinq secondes et une limite de
  réponse d'un Mio. Alimenter `NimbusJwtDecoder.withJwkSource`, puis
  conserver RS256, le validateur d'issuer, le validateur d'horodatage
  injectable et les contrôles de claims Cognito.
- **Vérifications.** Vérification des signatures des API Spring Security 7.2
  et Nimbus installées, et `git diff --check` sans erreur. Pas de tests exécutés.

## 2026-12-19T11:09:58+01:00 — Ranger les couches Catalog et Generation

- **Auteur et motif.** Codex, agent principal. Rendre les contrôleurs,
  services, repositories et fichiers de configuration plus faciles à repérer
  dans les features `catalog` et `generation`.
- **Fichiers déplacés.** `CatalogController` vers `catalog/controller`,
  `CatalogService` vers `catalog/service` et `CatalogRepository` vers
  `catalog/repository`. Dans `generation`, `GenerationController` va vers
  `controller`; `GenerationService`, `GenerationQueryService`,
  `GenerationTrackingService`, `GenerationExecution` et `RequirementsWorkflow`
  vers `service`; les quatre repositories vers `repository`; enfin
  `GenerationProperties`, `GenerationRateLimit` et
  `SqsGenerationConfiguration` vers `config`.
- **Limite.** Seuls les fichiers entrant dans ces catégories ont été déplacés.
  Les déclarations `package` et les autres sources restent intactes afin de
  respecter le périmètre demandé et de préserver les accès package-private.
  La disposition physique des sources diffère donc du nom de package Java.
- **Vérifications.** Contrôle du contenu des deux arborescences après
  déplacement. Pas de compilation ni de tests exécutés.

## 2026-12-19T11:20:27+01:00 — Résoudre les packages incohérents

- **Auteur et motif.** Codex, agent principal. Corriger les déclarations de
  packages des fichiers déplacés qui créaient des conflits de résolution
  dans `catalog` et `generation`.
- **Fichiers modifiés.** Les trois fichiers `CatalogController`,
  `CatalogService`, `CatalogRepository` et `GenerationProperties` déclarent
  maintenant le package feature déjà utilisé par leurs dépendances et leurs
  imports. Aucun fichier hors de ces dossiers n'a été modifié.
- **Vérifications.** Recherche de toutes les déclarations de package et
  imports dans `catalog` et `generation`. Aucune compilation ou suite de tests
  n'a été lancée.

## 2026-12-19T11:40:48+01:00 — Corriger la résolution de generation

- **Auteur et motif.** Codex, agent principal. La séparation en sous-packages
  introduisait des erreurs de compilation et rendait inaccessibles les types
  et méthodes package-private fortement partagés dans la feature.
- **Décision.** Garder un seul package Java `com.courseai.api.generation`
  pour préserver ces contrats internes et les imports utilisés entre ses
  composants. Les fichiers restent physiquement rangés sous `controller`,
  `service`, `repository` et `config`. Les sources déplacées ont été
  restaurées depuis la copie de vérification pré-refactor avant d'appliquer
  cette correction.
- **Vérifications.** `mvn -o -Dmaven.compiler.fork=true -DskipTests compile`
  réussit avec Java 25 dans un répertoire isolé. `git diff --check` ne remonte
  aucune erreur. Aucun test n'a été exécuté.
- **Limite.** Le nom de package Java ne reflète pas les sous-dossiers physiques.
  Une séparation en packages distincts demandera de rendre publics et de
  stabiliser les contrats échangés entre contrôleur, services, repositories,
  transport SQS et tests.

## 2026-12-19T14:45:36+01:00 — Réparer backend/api après le rangement des couches

- **Auteur et motif.** Claude, agent principal, à la demande du mainteneur.
  Les entrées de 11:09 à 11:40 ne décrivaient plus l'état réel : l'API ne
  compilait plus et un correctif du 2026-12-17 avait été perdu.
- **Origine.** La séparation en sous-packages a remplacé des types imbriqués
  par leur nom court et élargi des visibilités. La restauration de
  `generation` est partie de la copie Codex `course-ai-api-final-check`
  (2026-12-17 01:26), antérieure au correctif `retryable`. Après la remise
  à plat des fichiers (~11:51), les noms courts n'avaient plus d'import.
- **Corrections.** Requalifier `GenerationQueryService.JobView/Status/Result`
  dans `GenerationController`, `GenerationProperties.Admission` dans
  `GenerationService` et `GenerationRateLimit`,
  `GenerationProperties.Requirements` dans `RequirementsWorkflow` et
  `GenerationExecution.Reservation` dans `GenerationFlowTests`.
  Rétablir `Boolean.TRUE.equals(result.retryable())` dans
  `GenerationExecution` : un échec sans `retryable` levait une NPE.
  Ajouter le test `aFailureWithoutRetryableIsTerminal`. Remettre en
  package-private `GenerationModels`, `GenerationJson`,
  `SqsGenerationTransport` et les records de `CatalogModels` (sauf
  `CourseDetail`, utilisé par `generation`). Supprimer les dossiers vides
  `catalog/{controller,service,repository}`.
- **Décision.** Chaque feature Java reste un package plat. Les fichiers
  sont rangés à la racine de leur feature, contrairement à l'entrée de
  11:40. Les profils backend Claude et Codex (`.claude/agents/`,
  `.codex/agents/`, guides associés) visent désormais Spring, Flyway et
  le contrat `backend/api/.../openapi.json` au lieu de Go, Goose et sqlc.
- **Vérifications.** `mvn -o test` avec Java 25 sur une copie hors OneDrive
  des sources corrigées : 12 tests réussis, dont `GenerationFlowTests` sur
  PostgreSQL Testcontainers. Seuls les changements légitimes du 2026-12-18
  et du 2026-12-19 (Cognito, `RequestIdFilter`) diffèrent de la copie
  `course-ai-cognito-clock-check`. Le worker Go n'a pas été relancé.

## 2026-12-19T16:37:31+01:00 — Séparer catalog et generation en sous-packages

- **Auteur et motif.** Claude, agent principal, à la demande du mainteneur :
  ranger les fichiers de `catalog` et `generation` par responsabilité.
- **Disposition.** `catalog/{controller,service,repository,model}` et
  `generation/{controller,service,repository,config,messaging,model}`,
  avec des déclarations `package` alignées sur les dossiers.
  `GenerationModels` et `GenerationJson` vont dans `model`,
  `SqsGenerationTransport` dans `messaging`, `GenerationProperties`,
  `GenerationRateLimit` et `SqsGenerationConfiguration` dans `config`.
  Les tests restent dans `com.courseai.api.generation`.
- **Visibilité.** Les classes, records et méthodes appelés entre couches
  passent en `public`, ainsi que `GenerationJson.NODES` et le
  constructeur de `SqsGenerationTransport`. Les contrôleurs, les
  constructeurs de beans et les membres privés gardent leur visibilité.
  Cela remplace la règle « package plat » de l'entrée précédente. Les
  profils backend Claude et Codex sont mis à jour en conséquence.
- **Vérifications.** `mvn -o test` avec Java 25 sur une copie hors OneDrive :
  compilation réussie et 12 tests réussis, dont `GenerationFlowTests` sur
  PostgreSQL Testcontainers.

## 2026-12-19T16:50:07+01:00 — Ajouter les CLAUDE.md

- **Auteur et motif.** Claude, agent principal, à la demande du mainteneur :
  rendre les consignes du dépôt lisibles automatiquement par Claude Code.
- **Fichiers.** `CLAUDE.md`, `backend/CLAUDE.md` et `frontend/CLAUDE.md`
  sont des copies à l'identique des `AGENTS.md` voisins. `.claude/README.md`
  indique de modifier chaque paire ensemble.
- **Vérifications.** Contenus comparés octet par octet avec `cmp`.

## 2026-12-19T17:24:00+01:00 — Rendre le TargetBrief cohérent entre le worker et l'API

- **Auteur et motif.** Claude, agent principal, à la demande du mainteneur :
  corriger les quatre problèmes relevés dans la note Obsidian
  `Project/Course-Ai/Technical/targetbrief-structures-de-donnees.md`
  avant la refonte de la structure du brief.
- **Validations exécutées.** `courseai.Generator.AnalyzeRequirements`
  applique `RequirementsUpdate.Validate` : `ValidateDraft`, ou
  `ValidateComplete` pour `ready_for_confirmation`. Il vérifie aussi la
  cohérence de la décision. Un échec est renvoyé comme
  `invalid_model_output`, donc réessayable. `GenerateArchitecture` refuse,
  sans appeler le LLM, un brief non confirmé (`confirmedAt`,
  `resolution.confirmedByUser`) ou incomplet. Les budgets de questionnaire
  restent vérifiés par Spring.
- **Confirmation Java.** `TargetBriefJson` (nouveau, transformations pures)
  remplace la copie brute du brouillon. Chaque analyse incrémente
  `version`, remet `confirmedAt`, `confirmedByUser`, `assumptions` et
  `conflicts` à leur état de brouillon, et met à jour `evidence` à partir
  des `ProposedChanges` au statut `known`. Les autres statuts retirent la
  preuve du champ. La confirmation garde la version du brouillon et pose
  `confirmedAt` et `confirmedByUser = true`. Elle copie les hypothèses et
  conflits de la session et marque les preuves `confirmed`.
- **Noms de champs.** Tous les types du brief ont des tags `json` en
  lowerCamelCase, avec `referenceUrl` comme dans OpenAPI. Le décodage Go
  lit encore les anciens briefs en PascalCase. La migration
  `V022__canonical_target_brief_json.sql` convertit les briefs stockés et
  complète la `resolution` des briefs confirmés auparavant. Les clés
  d'enveloppe (`DraftBrief`, `Update`, `Session`…) ne changent pas. Le
  schéma JSON envoyé au LLM est identique, à part `referenceURL` devenu
  `referenceUrl`.
- **Source unique.** `workers/internal/domain/brief_vocabulary.go` porte
  les enums et les 58 chemins de champ. Les `Validate()` et le schéma LLM
  (`schemas.go`) les lisent. `brief_contract_test.go` compare noms et enums
  avec `TargetBriefResponse` dans OpenAPI. Le contrat OpenAPI et les types
  frontend ne changent pas.
- **Vérifications.** `go build`, `go vet` et `go test ./internal/...` dans
  `backend/workers` : tous les paquets passent, dont les nouveaux tests de
  contrat et de validation. `mvn -o test` avec Java 25 sur une copie hors
  OneDrive : 14 tests réussis, dont `GenerationFlowTests` sur PostgreSQL
  Testcontainers et le nouveau `TargetBriefJsonTests`. V022 a été vérifiée
  sur PostgreSQL 17 avec des données PascalCase. Les vérifications
  frontend n'ont pas été relancées, car le contrat est inchangé.
- **Limites.** Le prompt d'analyse n'a pas été modifié et garde ses écarts
  avec le code (`currentLevel` sans `expert`, exigences du projet final).
  Le worker ne vérifie pas que les dates fournies par le modèle sont au
  format RFC 3339 avant le décodage. L'agrégat Go historique
  (`GenerationRequest`, dépôt PostgreSQL) reste hors du parcours actif.

## 2026-12-19T19:05:00+01:00 — Retirer Amazon Bedrock du worker

- **Auteur et motif.** Claude, agent principal, à la demande du mainteneur :
  supprimer Bedrock du worker Go en gardant l'interface `LLMProvider`.
- **Changements.** Suppression de `workers/internal/infrastructure/bedrock/`
  (adaptateur, schéma d'analyse, erreurs et tests), de `BedrockConfig`, de
  la constante `LLMProviderBedrock` et du cas Bedrock dans
  `cmd/worker/app.go`. `go mod tidy` retire
  `aws-sdk-go-v2/service/bedrockruntime` ; le SDK AWS reste pour SQS. Les
  clés de log `aws_request_id` et `bedrock_latency_ms` ne sont plus
  autorisées. `.env.example`, les deux README et le commentaire de
  `scripts/start-sqs-worker.ps1` ne mentionnent plus Bedrock. Aucune
  infrastructure versionnée ne référençait Bedrock.
- **Vérifications.** `gofmt`, `go build ./...`, `go vet ./...` et
  `go test ./...` dans `backend/workers` : tous les paquets passent.
- **Limites.** La sélection du fournisseur par `LLM_PROVIDER` (OpenAI ou
  mock) est encore présente ; son remplacement par un câblage explicite
  attend le choix du fournisseur par le mainteneur.

## 2026-12-19T19:20:00+01:00 — Câbler OpenAI comme seul fournisseur du worker

- **Auteur et motif.** Claude, agent principal. Le mainteneur a choisi
  OpenAI comme seul fournisseur et demandé que le passage au mock reste un
  changement de quelques lignes dans `cmd`.
- **Changements.** `LLM_PROVIDER`, `LLMConfig.Provider` et les constantes
  `LLMProviderOpenAI` et `LLMProviderMock` sont supprimés. `LoadWorker`
  charge et valide toujours `OpenAIConfig`. `cmd/worker/app.go` câble le
  fournisseur dans `newLLMProvider`, sans `switch`. Son commentaire montre
  la ligne à renvoyer pour utiliser `mockllm.Provider{}`. L'interface
  `courseai.LLMProvider` et le paquet `mockllm` ne changent pas.
  `.env.example` et les README ne citent plus `LLM_PROVIDER`.
- **Vérifications.** `gofmt`, `go vet ./...` et `go test -count=1 ./...`
  dans `backend/workers` : tous les paquets passent. Un premier passage a
  échoué sur `TestHeartbeatRenewsLeaseUntilContextEnds` (test sensible au
  temps, sans lien avec ce changement). Le test passe 5 fois sur 5 avec et
  sans le changement, et le passage complet suivant est vert. Le worker
  n'a pas été démarré.
- **Limites.** Le démarrage local exige désormais `OPENAI_API_KEY` et
  `OPENAI_MODEL`. Les deux sont renseignées dans `backend/workers/.env`
  sur le poste du mainteneur. `mockllm` n'est plus référencé par le
  démarrage et n'a pas de test propre.

## 2026-12-20T16:25:00+01:00 — Appliquer l'audit des requêtes SQL de l'API

- **Auteur et motif.** Claude, agent principal, à la demande du mainteneur :
  appliquer les points de l'audit SQL du 2026-12-20 (requêtes de
  `backend/api`, schéma et migrations).
- **Fichiers.**
  - `backend/api/src/main/java/com/courseai/api/common/jdbc/Rows.java`
    ajouté : lecture des UUID, instants (`timestamptz`) et JSON, listes de
    colonnes, échappement des jokers `LIKE`.
  - `catalog/repository/CatalogRepository.java` : colonnes explicites en
    constantes (plus de `select *` ni de sorties brutes du LLM), chargement
    des leçons d'un cours en une requête, exercices et quiz chargés par lot
    et filtrés sur le propriétaire, recherche échappée, filtres d'enum
    castés côté paramètre, `markComplete` qui renvoie les dates stockées.
  - `catalog/service/CatalogService.java` : détail de cours, module et
    leçons construits en 4 à 5 requêtes au lieu d'une par module et deux
    par leçon.
  - `generation/repository/GenerationRepository.java` : colonnes explicites,
    `summaries` remplace `list` (cours, session, état du contenu et premier
    job échoué en une requête), `current` aligné sur l'index unique.
  - `generation/repository/CourseMaterialRepository.java` : état du cours
    lu dans la vue, modules, leçons, exercices et quiz insérés en une
    instruction par `jsonb_to_recordset`, entrée de `lesson_plan` sans
    jointure aux leçons.
  - `generation/repository/GenerationTrackingRepository.java` et
    `generation/service/GenerationTrackingService.java` : événements filtrés
    sur le propriétaire.
  - `generation/service/GenerationQueryService.java` : liste sans N+1.
  - `generation/repository/RateLimitRepository.java` ajouté et
    `generation/config/GenerationRateLimit.java` modifié : SQL déplacé dans
    un repository, seules les méthodes POST, PUT, PATCH et DELETE consomment
    le budget.
  - `generation/repository/RetentionRepository.java`,
    `generation/config/RetentionProperties.java` et
    `generation/maintenance/GenerationRetention.java` ajoutés : purge
    planifiée par lots (`skip locked`).
  - `src/main/resources/sql/generation-tracking.sql` : utilise
    `lesson_has_content`.
  - `db/migration/V023__query_aligned_indexes.sql` ajouté : index des clés
    étrangères, index de listes par `updated_at`, index des jobs actifs et
    de l'inbox, suppression des index redondants ou inutilisés.
  - `db/migration/V024__schema_consistency.sql` ajouté : fonction
    `lesson_has_content` et vue réécrite, `timestamptz` pour les tables de
    contenu, clé étrangère composite `(request_id, owner_id)`, contraintes
    de vocabulaire, triggers de révision par instruction.
  - `db/migration/V025__drop_unused_columns.sql` ajouté.
  - `application.yaml`, `application-dev.yaml`, `application-test.yaml` :
    configuration JPA retirée, verrou Flyway de session, section
    `app.generation.retention` (coupée en test).
  - `pom.xml` : `spring-boot-starter-data-jpa` remplacé par
    `spring-boot-starter-jdbc` (aucune entité JPA).
  - `src/test/java/com/courseai/api/catalog/CatalogQueryTests.java` ajouté.
  - `backend/README.md` : migrations V023 à V025 et rétention.
- **Décisions.**
  - La purge vit dans l'API : le worker n'ouvre plus de connexion
    PostgreSQL (recommandation de l'audit, retenue par le coordinateur).
  - Les contraintes de vocabulaire restent `NOT VALID` avec un
    avertissement si des lignes anciennes portent d'autres valeurs, pour ne
    pas bloquer un déploiement.
  - Non appliqués : suppression des valeurs d'enum inutilisées de
    `course_generation_status` (reconstruction du type nécessaire), index
    trigramme pour la recherche (inutile tant que le filtre propriétaire
    est sélectif), verrou global de capacité conservé (il garantit la
    limite de jobs en attente). La couche PostgreSQL du worker Go
    (`internal/db`, `sqlc.yaml`, `infrastructure/postgres`, `jobs`) n'est
    pas retirée ; elle ne suit plus le schéma.
- **Vérifications.** `./mvnw test` avec JDK 25 et Testcontainers
  (PostgreSQL 19) : 21 tests verts, dont les 14 existants et 7 nouveaux.
  Migration testée aussi sur une base remplie jusqu'à V022 puis montée à
  V025 : conversion UTC conservée, contrainte sur un statut inconnu laissée
  `NOT VALID` avec avertissement, index valides.
- **Limites.** Aucun commit ni push. L'OpenAPI déclare toujours un 429
  possible sur quelques GET, qui ne sont plus limités. Les tests Go du
  worker n'ont pas été lancés.

## 2026-12-20T17:20:00+01:00 — Retirer les statuts de cours inutilisés et la couche PostgreSQL du worker

- **Auteur.** Claude (Opus 5.5), session Claude Code du projet CourseAi.
- **Motif et résultat.** Le demandeur a demandé de retirer les valeurs
  d'enum inutilisées et la couche PostgreSQL du worker Go, laissées de côté
  par l'entrée précédente. `course_generation_status` ne garde que les cinq
  statuts écrits par l'API et le worker ne contient plus de code, de
  configuration ni de dépendance PostgreSQL.
- **Fichiers.**
  - `backend/api/src/main/resources/db/migration/V026__drop_unused_course_statuses.sql`
    ajouté : reconstruction du type sans `analysis_pending`,
    `analysis_completed`, `architecture_generating`, `structure_generated`,
    `lessons_generated` ; défaut de `courses.status` à `lessons_generating`.
  - `V025__drop_unused_columns.sql` : commentaire renvoyant à V026 (V025
    n'a pas encore été déployée).
  - `CatalogModels.java`, `static/openapi.json`,
    `frontend/src/shared/api/schema.gen.ts` : liste des statuts de cours
    réduite.
  - `CatalogQueryTests.java` : test du type, du défaut et du filtre.
  - Worker supprimé : `internal/db/**`, `internal/infrastructure/postgres/**`,
    `internal/infrastructure/jobs/**`, `internal/infrastructure/clock/**`,
    `internal/application/services/**`, `internal/application/jobqueue/**`,
    les fichiers `contract` de dépôts, jobs, livraison outbox, suivi,
    historique, pagination et erreurs, `tests/integration/**`,
    `tests/testkit/**`, `sqlc.yaml`, `internal/config/requirements*.go`.
  - Worker modifié : `internal/config/config.go`, `sqs.go` et leurs tests
    (configuration du seul worker SQS, `Load()` remplace `LoadAPI`,
    `LoadWorker`, `LoadQueueWorker` et `LoadDatabase`) ;
    `internal/infrastructure/sqs/broker.go` et son test (protocole de
    livraison v1 `Publish`/`Receive` retiré) ;
    `internal/shared/diagnostic/error.go` (code `postgres_*` retiré) ;
    `cmd/worker/app.go`, `health.go`, `runtime_test.go` ;
    `internal/domain/statuses.go`, `course.go` et leurs tests ;
    `tests/architecture/dependencies_test.go` (interdit tout pilote de base) ;
    `go.mod`/`go.sum` (`go mod tidy` retire pgx) ; `Makefile` (cibles sqlc
    et intégration retirées) ; `.env.example` ; `README.md`.
  - `scripts/start-sqs-worker.ps1` : `GENERATION_QUEUE_TRANSPORT` retiré.
  - `backend/README.md` : V026 et absence de variables de base pour le worker.
- **Décisions.**
  - Les anciens statuts restants sont convertis vers l'étape courante la
    plus proche (`lessons_generated` vers `content_generating`, les autres
    vers `lessons_generating`) plutôt que de faire échouer la migration.
  - Le worker n'accepte plus que le transport SQS : `GENERATION_QUEUE_TRANSPORT`,
    `GENERATION_WORKER_ENABLED`, `DATABASE_URL`, `DB_*` et les réglages de
    rétention, reprise et réconciliation du worker sont ignorés. Les deux
    files sont validées au chargement.
  - Le domaine Go garde ses agrégats (cours, demande, questionnaire), utilisés
    comme modèles d'échange ; seule la machine d'états des cours suit les
    statuts retirés. Le reste du code de domaine propre à l'ancien
    orchestrateur n'est pas nettoyé dans ce lot.
- **Vérifications.** `go vet ./...` et `go test -count=1 ./...` dans
  `backend/workers` : verts. `./mvnw test` (JDK 25, Testcontainers) :
  22 tests verts. Montée testée sur une base V025 contenant six cours aux
  statuts anciens et actuels : conversion attendue, type et défaut corrects.
- **Limites.** Aucun commit ni push. Déployer la migration avant de servir
  un frontend qui filtrerait encore sur un ancien statut. Les `.env` locaux
  qui gardent des variables retirées restent valides.

## 2026-12-20T17:40:00+01:00 — Ajouter le request-id aux logs de l'API (Claude)

- **Raison.** Ajouter au suivi de version `backend/api/src/main/resources/logback-spring.xml`, resté hors du commit précédent, après avoir vérifié qu'il expose le request-id.
- **Fichiers.** `backend/api/src/main/resources/logback-spring.xml` : motif console `%d %-5level [%X{request_id}] %logger{36} - %msg`.
- **Décisions.** La clé MDC `request_id` est celle posée par `common/http/RequestIdFilter` (en-tête `X-Request-ID` valide repris, sinon UUID). Aucun `logging.pattern` dans les `application*.yaml` n'entre en conflit.
- **Vérifications.** Suite Maven complète (JDK 25, Testcontainers, copie hors OneDrive) : 22 tests verts, le motif est appliqué au démarrage. Test jetable non commité : un log émis dans `RequestIdFilter` sort avec `[check-abc-123]`, un log hors requête avec `[]`.
- **Limites.** Seul l'appender console est déclaré. L'export OTLP des logs (`management.logging.export.otlp`) suppose un appender OpenTelemetry qui n'est pas configuré ici, ni avant ce fichier.

## 2026-12-20T17:55:00+01:00 — Envoyer les logs de l'API au collecteur OpenTelemetry (Claude Opus 5.5)

- **Raison.** L'export OTLP des logs était activé (`management.logging.export.otlp`) mais rien ne le recevait : Spring Boot crée l'exportateur, pas le pont depuis Logback.
- **Fichiers.**
  - `backend/api/pom.xml` : `io.opentelemetry.instrumentation:opentelemetry-logback-appender-1.0` en `2.34.0-alpha` (propriété `opentelemetry-logback-appender.version`, version non gérée par le BOM Spring Boot 4.2.0 ; elle cible l'API OpenTelemetry 1.68.0 que tire Spring Boot).
  - `backend/api/src/main/resources/logback-spring.xml` : appender `OTEL` branché sur le root à côté de la console, `mdcAttributesIncluded=request_id`.
  - `backend/api/src/main/java/com/courseai/api/common/observability/OpenTelemetryLogging.java` : installe l'appender avec le bean `OpenTelemetry` au démarrage.
  - `backend/api/src/test/java/com/courseai/api/common/http/RequestIdLoggingTests.java` : un log émis dans `RequestIdFilter` sort en console avec `[req-123]` et arrive au SDK avec l'attribut `request_id`.
  - `backend/README.md` : diagnostic local.
- **Décisions.** `captureMdcAttributes` est déprécié dans cette version, d'où `mdcAttributesIncluded`. Les logs émis avant l'installation (démarrage de Spring) ne partent pas au collecteur, seulement en console.
- **Vérifications.** Suite Maven complète (JDK 25, Testcontainers, copie hors OneDrive) : 23 tests verts, aucun avertissement Logback.
- **Limites.** Pas de vérification de bout en bout contre un collecteur réel (profil Compose `telemetry`/`lgtm` non lancé). Aucun push.

## 2026-12-20T22:00:00+01:00 — Fixer PostgreSQL 18.3 et tester les échanges SQS relevés par l'audit (Claude)

- **Raison.** Demande du mainteneur : utiliser `postgres:18.3` dans tout le projet (le tag `latest` faisait expirer Testcontainers après un nettoyage de Docker) et couvrir par des tests les points de l'audit du workflow de génération qui n'en avaient pas.
- **Fichiers.**
  - `backend/api/compose.yaml`, `backend/api/src/test/java/com/courseai/api/TestcontainersConfiguration.java`, `catalog/CatalogQueryTests.java`, `generation/GenerationFlowTests.java` : `postgres:latest` remplacé par `postgres:18.3`. Le montage `/var/lib/postgresql` attendu par l'image 18 était déjà en place.
  - `backend/api/src/test/java/com/courseai/api/generation/SqsGenerationTransportTests.java` (nouveau, 8 tests) : `SqsGenerationTransport` avec un faux `SqsClient` en mémoire sur PostgreSQL Testcontainers. Publication par `relay()` et outbox `published` ; échec d'envoi remettant l'outbox en `pending` ; suppression après `apply` réussi ; résultat dupliqué appliqué une fois ; résultat empoisonné et résultat illisible non supprimés ; expiration vers `retry_scheduled` (dispatch_seq 2, nouvelle ligne d'outbox) puis `failed` à la dernière tentative ; résultat tardif ignoré et supprimé.
  - `backend/workers/internal/infrastructure/sqs/result_worker_test.go` (nouveau, 4 tests, 10 sous-cas) : faux client SQS et faux générateur. Commande illisible ni acquittée ni suivie d'un résultat ; erreur du générateur publiée en `failed` avec `errorCode` et `retryable` (429 et 500 réessayables, 401 non, échéance réessayable, erreur non typée `operation_failed`) puis acquittée ; succès publié puis acquitté ; échec de publication sans acquittement.
- **Décisions.** Aucun code de production modifié. Deux tests documentent le comportement actuel jugé défectueux par l'audit, avec un commentaire qui y renvoie : côté API, un résultat empoisonné est annulé, n'est jamais supprimé et laisse le job `running` jusqu'au délai de résultat ; côté worker, une commande illisible n'est ni acquittée ni signalée. Le worker Go lit les erreurs OpenAI par les interfaces `ErrorCode()`/`Retryable()` ; le test utilise une erreur de même contrat, la classification des statuts HTTP restant couverte par `openai/errors_test.go`. Un échec d'envoi laisse le job `running` (passé dans la transaction de réservation) : le test le constate.
- **Vérifications.** `go vet ./...` et `go test -count=1 ./...` dans `backend/workers` : verts ; `go test -race` sur le paquet `sqs` : vert. `.\mvnw.cmd test` (JDK 25, Testcontainers `postgres:18.3`) : 31 tests verts (23 existants + 8 nouveaux), BUILD SUCCESS.
- **Volumes.** Aucun volume ni conteneur supprimé, modifié ou recréé. Le volume existant `course-ai_postgres18_data` (conteneur `course-ai-postgres`, 18.3) contient le schéma Goose de l'ancien backend Go (version 17, 13 tables, 5 cours) et aucune table `flyway_schema_history` : l'API Java ne peut pas démarrer dessus sans reprise. Décision du mainteneur (cartes du 2026-12-20T23:05 puis 23:10+01:00) : repartir sur une base neuve. `backend/api/compose.yaml` garde donc la clé `postgres_data`, résolue en `course-ai_postgres_data` (vérifié par `docker compose --env-file ../infrastructure/.env config`), volume qui sera créé vide au premier `up`. L'ancien volume reste intact et inutilisé. La bascule n'a pas été faite : `docker compose --env-file ../infrastructure/.env up -d postgres` depuis `backend/api` recréera le conteneur `course-ai-postgres` (un essai `--dry-run` l'annonce).
- **Limites.** Rien n'est commité. Pas de test du chemin « leçon sans titre » (même mécanisme d'annulation que la sortie d'analyse invalide testée).

## 2026-12-22T12:18:00+01:00 — Sortir contract du dossier application du worker (Claude)

- **Raison.** Demande du mainteneur : déplacer `contract` hors de `application` et supprimer `application`, qui ne contenait plus que ce paquet.
- **Fichiers** (sous `backend/workers/`).
  - `internal/application/contract/{ai_generator,doc}.go` déplacés sans modification vers `internal/contract/` ; `internal/application/` supprimé.
  - Imports mis à jour : `internal/infrastructure/courseai/{generator,brief_validation_test,generator_dependencies_test}.go`, `internal/infrastructure/courseai/dto/{analysis,analysis_test,architecture,architecture_test}.go`, `internal/infrastructure/openai/client_test.go`, `internal/infrastructure/sqs/{result_worker,result_worker_test}.go`.
  - `tests/architecture/dependencies_test.go` : la couche `application/contract` devient `contract`, avec les mêmes dépendances autorisées ; cas particulier `application` retiré de `dependencyLayer`.
- **Décisions.** Aucun changement de comportement. Les entrées antérieures du journal gardent les anciens chemins.
- **Vérifications.** `go vet ./...` et `go test -count=1 ./...` dans `backend/workers` : verts.
- **Limites.** Rien n'est commité.

## 2026-12-22T15:20:39+01:00 — Commit de tous les changements en attente (Claude)

- **Raison.** Demande du mainteneur : un commit complet de l'état actuel du projet.
- **Contenu.** Les deux entrées précédentes (PostgreSQL 18.3 et tests SQS, sortie de `contract`), ainsi que des modifications de `backend/api` présentes dans la copie de travail sans entrée dans ce journal : `asText` remplacé par `asString`, validation de `RetentionProperties` par `@AssertTrue`, `Cache-Control: no-store` sur la réponse 429, attente des tâches SQS à l'arrêt du scheduler, notes de relecture en fin de `CatalogRepository.java`.
- **Décisions.** Code commité tel quel. Les fichiers `.env` restent ignorés par git.
- **Vérifications.** `go build`, `go vet` et `go test ./...` dans `backend/workers` : verts. Suite Maven (JDK 25, Testcontainers, copie hors OneDrive) : 31 tests verts.
- **Limites.** Frontend non testé (aucun changement). Aucun push.

## 2026-12-22T18:13:23+01:00 — Confier la conversion de casse de GenerationJson à Apache Commons (Claude)

- **Raison.** Demande du mainteneur : utiliser une bibliothèque externe pour convertir les noms d'une casse à l'autre dans `GenerationJson`.
- **Fichiers** (sous `backend/api/`).
  - `pom.xml` : `org.apache.commons:commons-text` 1.15.0 (propriété `commons-text.version`), qui apporte `commons-lang3`.
  - `src/main/java/com/courseai/api/generation/model/GenerationJson.java` : `publicKey` découpe le nom avec `StringUtils.splitByCharacterTypeCamelCase` puis l'assemble avec `CaseUtils.toCamelCase`.
  - `src/main/java/com/courseai/api/generation/model/TargetBriefJson.java` : cas particulier `referenceURL` retiré, la conversion générale donne déjà `referenceUrl`.
  - `src/test/java/com/courseai/api/generation/GenerationJsonTests.java` (nouveau, 13 cas).
- **Décisions.** Guava `CaseFormat` écarté : il découpe les sigles lettre par lettre (`ID` donne `iD`), et `SnakeCaseStrategy.translate` de Jackson 3, qui aurait pu les préparer, est protégé. Tous les sigles sont désormais normalisés, pas seulement `ID` en fin de nom, et le snake_case est accepté en entrée.
- **Vérifications.** Suite Maven (JDK 25, Testcontainers, copie hors OneDrive) : 44 tests verts. Comparaison jetable de l'ancienne et de la nouvelle conversion sur 801 identifiants relevés dans le worker et l'API : hors snake_case, `ReferenceURL` est le seul nom de champ lu par l'API dont le résultat change, vers le nom du contrat.
- **Limites.** Rien n'est commité.

## 2026-12-22T18:45:32+01:00 — Typer les statuts de génération et refermer la validation des listes (Claude)

- **Raison.** Le mainteneur a demandé de vérifier les DTO de `GenerationModels`, puis d'appliquer les quatre améliorations proposées.
- **Fichiers** (sous `backend/api/` sauf mention contraire).
  - `generation/model/GenerationModels.java` : enums `PipelineStatus`, `JobStatus`, `RequirementsStatus` et `ResultStatus` ; `@NotNull` sur les éléments de `Answers.answers`. `catalog/model/CatalogModels.java` : enum `CourseStatus`.
  - `generation/service/GenerationService.java` : `@NotNull` sur les éléments de `RetryOperations.operations`.
  - Chaînes de statut remplacées par ces enums dans les services `Generation{Service,Execution,QueryService,TrackingService}` et `RequirementsWorkflow`, les repositories `Generation`, `Dispatch`, `CourseMaterial` et `Catalog`, et `SqsGenerationTransport`.
  - `application.yaml` : `spring.jackson.datatype.enum.fail-on-numbers-for-enums`. Sans lui, `0` était lu comme `analysis`.
  - `static/openapi.json` : `cancelled` retiré du statut du questionnaire ; `frontend/src/shared/api/schema.gen.ts` régénéré.
  - Tests : `StatusVocabularyTests` (nouveau), trois cas ajoutés à `GenerationFlowTests`, adaptation de `SqsGenerationTransportTests`, `WorkerResultJsonTests` et `CatalogQueryTests`.
- **Décisions.** Constantes en minuscules comme `Kind` : le nom est la valeur JSON et SQL, donc aucune valeur échangée ne change. `CourseStatus` est dans `catalog`, dont `generation` dépend déjà. Les événements de suivi gardent des chaînes, car leur vocabulaire est plus large (`pipeline`, `superseded`). `StatusVocabularyTests` lit les sources Go voisines et demande donc le dépôt complet. Les annotations Jackson restent dans `com.fasterxml.jackson.annotation`, le paquet prévu par Jackson 3.
- **Vérifications.** Suite Maven (JDK 25, Testcontainers, copie hors OneDrive, trois lots) : 49 tests verts. Frontend : `typecheck` et 8 tests verts. Worker non modifié.
- **Limites.** Rien n'est commité. Une session stockée avec un statut inconnu, possible seulement si la contrainte de V024 est restée `NOT VALID`, ferait désormais échouer sa lecture ; la base de développement n'en contient pas. Constaté sans être corrigé : les erreurs 400 de validation ou de JSON illisible renvoient `{title, status, detail}` au lieu du `{code, message}` d'OpenAPI ; `ApiErrorAdvice` n'est pas utilisé pour elles, probablement à cause de `spring.mvc.problemdetails.enabled`. Le worker Go déclare encore `cancelled` pour le questionnaire.

## 2026-12-22T18:57:00+01:00 — Un seul format de nom JSON, titre du suivi et corps des erreurs (Claude)

- **Raison.** Demande du mainteneur : fixer une convention de nommage pour retirer les conversions de clés, puis corriger le titre vide du suivi et le format des erreurs 400.
- **Fichiers.**
  - Worker : tags `json` lowerCamelCase sur les types échangés de `internal/domain/` et `internal/contract/ai_generator.go` ; fonctions `lowerCamel*` retirées de `infrastructure/courseai/dto/analysis.go` et `architecture.go`.
  - API : clés camelCase dans `RequirementsWorkflow`, `GenerationExecution`, `GenerationQueryService`, `CourseMaterialRepository` et `TargetBriefJson` ; `GenerationJson` lit le nom tel quel (`publicShape` et `publicKey` retirés) ; double lecture des quiz retirée de `CatalogService` ; `commons-text` retiré de `pom.xml`.
  - `sql/generation-tracking.sql` : le titre se lit dans `confirmed_brief->>'title'`.
  - `common/http/ApiErrorAdvice.java` étend `ResponseEntityExceptionHandler` et `spring.mvc.problemdetails` est retiré d'`application.yaml` : les erreurs levées par Spring MVC ont le corps `{code, message}` d'OpenAPI.
  - Tests : `WorkerJsonNames` et `internal/contract/json_names_test.go` (nouveaux), `GenerationFlowTests`, `SqsGenerationTransportTests`, `TargetBriefJsonTests`, `WorkerResultJsonTests`, `result_worker_test.go`, `requirements_unlimited_test.go`. `GenerationJsonTests` supprimé avec la conversion qu'il testait.
  - `backend/README.md` : convention de nommage.
- **Décisions.** camelCase pour tout le JSON, sigles compris (`requestId`), snake_case pour SQL, valeurs d'enum inchangées. Cette entrée remplace celle de 18:13 sur Commons Text. Aucune migration : le mainteneur confirme que Course AI n'est pas déployé, la base de l'API n'est pas encore créée et l'émulateur SQS, arrêté, ne garde rien. Une base déjà remplie par l'API Java devrait convertir `requirements_sessions.payload`, `generation_analyses.payload` et `lesson_quizzes.questions`.
- **Vérifications.** `go vet ./...` et `go test -count=1 ./...` dans `backend/workers` : verts. Suite Maven (JDK 25, Testcontainers, copie hors OneDrive) : 37 tests verts, soit 49 moins les 13 de `GenerationJsonTests`, plus un. Le titre du suivi avant la création du cours et les erreurs 400 et 415 sont testés.
- **Limites.** L'API et le worker doivent être mis à jour ensemble. Les clés du prompt d'analyse changent pour les sigles (`iD` devient `id`) ; pas d'essai avec le fournisseur OpenAI réel. Frontend non relancé : ni OpenAPI ni les types générés ne changent dans ce lot. Aucun push.

## 2026-12-23T11:36:00+01:00 — Corriger les points de fiabilité SQS du rapport du 23 décembre (Claude)

- **Raison.** Demande du mainteneur : appliquer, dans l'ordre, toutes les corrections du rapport sur l'idempotence et les échanges SQS.
- **Fichiers.**
  - API (`backend/api/src/main/java/com/courseai/api/generation/`) : `messaging/SqsGenerationTransport`, `service/GenerationExecution`, `repository/DispatchRepository`, `config/GenerationProperties`, `config/SqsGenerationConfiguration`, `model/GenerationModels` ; `application.yaml` et `.env.example`.
  - Worker : `internal/infrastructure/sqs/result_worker.go`, `internal/config/config.go`, `.env.example`.
  - `scripts/start-sqs-worker.ps1`, `backend/README.md`, `backend/workers/README.md`.
  - Tests : `SqsGenerationTransportTests` (10 cas de plus), `GenerationFlowTests` (signature de `pending`), `result_worker_test.go` (5 cas de plus).
- **Décisions.**
  - `relay()` et `recover()` isolent chaque job. Une erreur définitive le met en échec (`invalid_command`), une erreur de base ou de transaction le reporte de 30 secondes. Une violation de contrainte PostgreSQL compte comme définitive.
  - Un résultat inexploitable termine la tentative (`invalid_result`). Il reste réessayable dans la limite des trois tentatives, car un nouveau calcul peut réussir ; c'était déjà le cas après 32 minutes d'attente.
  - `GENERATION_MAX_IN_FLIGHT` (20) limite les commandes envoyées. La limite est souple entre plusieurs instances de l'API.
  - La commande porte `expiresAt`, champ facultatif : `version` reste à 2. Le worker jette une commande périmée et borne son calcul à cette date.
  - Un job dont la commande n'est pas partie n'expire plus, et son délai repart à chaque réservation.
  - Le worker réessaie la publication pendant `GENERATION_JOB_PUBLISH_TIMEOUT` (2 min) en prolongeant la visibilité, et répond `invalid_command` à une version inconnue.
  - `maxReceiveCount` passe à 20 sur les résultats, la rétention des DLQ à 14 jours. `-Service dlq` affiche le nombre de messages qu'elles contiennent.
  - Le compteur `courseai.generation.results` distingue les résultats. L'API ignore les champs inconnus de l'enveloppe.
- **Vérifications.** JDK 25 et PostgreSQL 18.3, SQS simulé en mémoire : 46 tests Java verts sur 47, `ApiApplicationTests` n'a pas été lancé car il demande Docker. `go vet ./...`, `go test ./...` et `go test -race` sur `sqs`, `config` et `cmd/worker` : verts. Le script a tourné avec une fausse commande `aws`.
- **Limites.** Rien n'est commité. Aucun essai avec l'émulateur, AWS ou OpenAI. Les alarmes CloudWatch sont décrites dans le guide backend, pas créées.

## 2026-12-23T17:22:00+01:00 — Suivre les leçons écrites avant la fin de tous les plans (Claude)

- **Raison.** Demande du mainteneur après l'examen de `GenerationTrackingService` : avec un plan prêt sur trois, la phase `lesson_content` restait `blocked` pendant l'écriture des leçons, et une leçon en échec avait `retryable: false` alors que l'API acceptait sa relance.
- **Fichiers.** `backend/api/src/main/java/com/courseai/api/generation/service/GenerationTrackingService.java` ; tests `GenerationFlowTests` (un cas de plus) et `service/GenerationTrackingServiceTests` (nouveau).
- **Décisions.**
  - La phase `lesson_content` suit l'état de ses jobs. Elle vaut `blocked` s'il manque un plan et qu'aucune leçon n'est en attente, en cours ou en échec : il ne reste alors que des plans à attendre.
  - `retryable` ne dépend plus des plans des autres modules.
  - `PRIORITY` est visible dans son paquet pour qu'un test vérifie qu'elle contient chaque `JobStatus`.
  - Le contrat OpenAPI ne change pas : mêmes champs, mêmes valeurs.
- **Vérifications.** JDK 25 et PostgreSQL 18.3 : 41 tests Java verts (`GenerationFlowTests`, `SqsGenerationTransportTests`, `CatalogQueryTests`, `StatusVocabularyTests`, `GenerationTrackingServiceTests`, `TargetBriefJsonTests`, `WorkerResultJsonTests`).
- **Limites.** Rien n'est commité. Le frontend n'appelle pas encore `/tracking`, donc aucun essai à l'écran.

## 2026-12-23T17:49:00+01:00 — Ranger le domaine du worker par sujet (Claude)

- **Raison.** Demande du mainteneur : le domaine du worker devenait difficile à lire. Il mélangeait dans un seul paquet le brief, la collecte, le cours et un cycle de vie que l'API possède déjà.
- **Fichiers.**
  - `backend/workers/internal/domain/` : sous-paquets `brief`, `requirements`, `course` et `job` ; la racine ne garde que les validations communes. Valeurs de test dans `brief/brieftest` et `requirements/requirementstest`.
  - `internal/infrastructure/courseai/` : un fichier `schema_*.go` par étape et `validation.go`. `internal/infrastructure/sqs/` : `messages.go` et `visibility.go` sortis de `result_worker.go`.
  - `internal/shared/pointer` et `internal/shared/jsonutil` supprimés, `textutil` réduit aux fonctions utilisées.
  - Tests : `tests/architecture/dependencies_test.go`, `StatusVocabularyTests`, `WorkerJsonNames`. Guides : `backend/README.md`, `backend/workers/README.md`.
- **Décisions.**
  - Les constructeurs, transitions et statuts que seuls des tests appelaient sont supprimés : jobs, requêtes, pipeline et mutations de session appartiennent à l'API. Le domaine passe de 5048 à 2840 lignes, tests exclus.
  - `requirements` et `course` peuvent importer `brief`, jamais l'inverse. Un test d'architecture refuse tout autre lien.
  - Les noms JSON, les messages SQS et les schémas envoyés au modèle ne changent pas.
  - Un chemin de champ inconnu renvoie `brief.ErrInvalidFieldPath`, car `brief` ne connaît pas les erreurs de questionnaire.
  - Les règles d'un questionnaire généré (`QuestionnaireDraft.Validate` et ses dépendances) restent avec leurs tests, bien qu'aucun code de production ne les appelle.
- **Vérifications.** `go vet ./...`, `go test ./...` et `go test -race` sur `sqs` et `cmd/worker` : verts. Schémas du modèle comparés avant et après : identiques à l'octet près. JDK 25 et PostgreSQL 18.3 : 48 tests Java verts, `ApiApplicationTests` n'a pas été lancé car il demande Docker.
- **Limites.** Aucun essai avec l'émulateur SQS, AWS ou OpenAI. Un questionnaire généré invalide n'est toujours refusé qu'à l'analyse suivante.

## 2026-12-23T18:14:00+01:00 — Vérifier le questionnaire généré avant de l'envoyer (Claude)

- **Raison.** Accord du mainteneur sur la proposition faite après la réorganisation : un questionnaire invalide du modèle était montré à l'utilisateur, puis refusé seulement à l'analyse suivante.
- **Fichiers.** `backend/workers/internal/infrastructure/courseai/generator.go`, `validation.go` et `questionnaire_validation_test.go` (nouveau) ; `backend/README.md`.
- **Décisions.**
  - Après une décision `ask_questions`, le worker applique `QuestionnaireDraft.Validate`. Un refus devient `invalid_model_output`, que l'API réessaie dans la limite des trois tentatives.
  - Les quotas ne sont pas une erreur du modèle : l'API clôt alors la collecte avec sa raison. Le worker laisse donc passer un questionnaire trop long, et un questionnaire vide quand le quota est épuisé.
  - Le prompt ne change pas : il énonce déjà ces règles.
- **Vérifications.** `go vet ./...` et `go test ./...` verts, `go test -race` vert sur `courseai`. Le questionnaire du fournisseur `mockllm` est accepté.
- **Limites.** Rien n'est commité. Aucun essai avec un vrai modèle : la fréquence des refus n'est pas mesurée.

## 2026-12-23T19:40:00+01:00 — Décrire l'infrastructure AWS avec Terraform (Claude)

- **Raison.** Demande du mainteneur : remplir la partie Terraform pour un déploiement AWS en suivant l'infrastructure cible documentée. La cible lue est celle du plan de refactorisation cloud-native du vault (notes 00, 01, 04, 06, 08, 10, 11).
- **Fichiers.** `backend/infrastructure/terraform/**` (nouveau). Liens ajoutés dans `README.md`, `backend/README.md` et `docs/README.md`.
- **Décisions.**
  - Le plan confiait la plateforme à CDK et réservait Terraform à un laboratoire. La demande explicite remplace ce choix : Terraform est le seul propriétaire des ressources. Les notes du vault ne sont pas modifiées.
  - Le code actuel prime sur le plan quand ils divergent : deux images au lieu d'une, Flyway au lieu de Goose, deux files avec DLQ, droits SQS pour l'API, aucun accès à la base pour le worker.
  - Les services sont déclarés par digest d'image. `migration_image_digest` est séparé pour migrer avant de déployer.
  - La migration réutilise l'image de l'API avec `spring.context.exit=onRefresh`. Elle crée aussi le rôle SQL `course_ai_api`, sans droit sur le schéma.
  - Domaines séparés `app` et `api`, option de départ du plan. Inscription libre désactivée par défaut.
- **Vérifications.** Terraform 1.17.3 : `fmt`, `validate` et 5 tests de plan avec un fournisseur AWS simulé. La configuration rendue a été rejouée avec le JAR de l'API, JDK 25 et PostgreSQL 16 en TLS vérifié : 26 migrations, code 0, puis `/health/ready` à 200 avec le rôle restreint. Le collecteur ADOT v0.52.0 démarre avec sa configuration et reçoit logs, métriques et traces de l'API.
- **Limites.** Rien n'est commité ni créé sur AWS. Aucun `plan` sur un vrai compte. L'image de l'API (buildpacks), le worker dans ECS, l'export vers CloudWatch et la connexion Cognito restent à essayer. Aucun workflow GitHub n'utilise encore le rôle de livraison.

## 2026-12-26T22:02:00+01:00 — Refondre le brief, le questionnaire, les leçons MDX et les quiz (Claude)

- **Raison.** Demande du mainteneur : appliquer en entier le plan de refactorisation validé (note du vault `plan-refactorisation-brief-questionnaire-quiz-mdx.md`), phases 0 à 5.
- **Fichiers.**
  - Worker : `internal/domain/{brief,requirements,course}`, `internal/contract`, `internal/infrastructure/{courseai,mockllm,sqs}`, `prompts/` (sept prompts, `analysis.prompt.md` supprimé), corpus `internal/domain/course/testdata/mdx/`. `questionnaire_validation_test.go`, non commité, est repris dans les nouveaux tests.
  - API : migrations `V027` à `V030`, paquets `generation` et `catalog`, nouveau paquet `quiz`, `MdxCatalogController`, `application.yaml`, `.env.example`, `openapi.json`, nouveaux tests `ResponseContractTests`, `BriefOverridesTests` et `quiz/`.
  - Frontend : `features/course-reader`, `features/quiz`, `playgrounds/generation`, `playgrounds/course`, `shared/api`, jetons `info`, `success` et `warning` dans `index.css`, cinq composants shadcn (`badge`, `collapsible`, `scroll-area`, `separator`, `tabs`), tests Vitest et Playwright.
  - Guides : `backend/README.md`, `backend/AGENTS.md`, `backend/workers/README.md`, `frontend/README.md`, `frontend/docs/architecture.md`, `frontend/docs/ui-audit.md`.
- **Décisions.**
  - Un seul questionnaire fermé par demande, envoyé une fois, sans délai de réponse. Ses bornes sont configurables dans l'API et transmises au worker. Une demande non confirmée peut être annulée.
  - Les champs fermés du brief se corrigent à la confirmation. Le titre n'est pas modifiable.
  - Les leçons sont en MDX restreint, jamais évalué. Le catalogue est versionné en base dès la v1 et une version activée est immuable, ce qui prépare la page d'administration (phase 6, non faite).
  - L'API corrige les quiz : 80 % pour réussir, tentatives illimitées sur le même quiz, correction visible après une tentative.
  - V027 supprime les demandes de génération et leurs formations au lieu de les convertir : le mainteneur a choisi de repartir de bases vides.
  - Les statuts de session n'existent que dans l'API, le contrat et la base : le worker ne les lit pas.
  - Dépendances frontend : `remark-mdx`, `remark-parse`, `unified`, et `cn`, que les composants shadcn générés importent.
- **Vérifications.**
  - Worker : `go vet ./...` et `go test ./...` verts.
  - API : JDK 25 et PostgreSQL 18.3 avec Testcontainers, 72 tests verts.
  - Frontend : TypeScript, ESLint, Prettier et build verts, 84 tests Vitest, 27 tests Playwright sur mobile, tablette et bureau. Types régénérés identiques.
  - Parcours complet avec un test temporaire, non conservé : services et base réels de l'API, code de calcul réel du worker, fournisseur `mockllm`, HTTP local à la place de SQS. Formation générée avec et sans questionnaire, quiz passés, progression à 100 %.
- **Limites.** Rien n'est commité. Aucun essai avec un vrai modèle, l'émulateur SQS ou AWS : l'objectif de 95 % de leçons MDX valides reste à mesurer avec `courseai.lesson_mdx.validations`. Le frontend n'a pas été essayé contre l'API réelle. Il n'a pas d'OpenTelemetry : le repli d'une leçon en Markdown passe par `onFallback`. Les nouveaux écrans vivent dans l'atelier, pas encore dans des routes produit. Le code bash, Java, SQL, Dockerfile et HCL s'affiche sans coloration.

## 2026-12-27T00:40:00+01:00 — Retirer les AGENTS.md et les profils Codex (Claude)

- **Raison.** Demande du mainteneur : supprimer les `AGENTS.md` du projet et `.codex`.
- **Fichiers.**
  - Supprimés : `AGENTS.md`, `backend/AGENTS.md`, `frontend/AGENTS.md`, `.codex/agents/` (guide et quatre profils TOML), et `.local/AGENTS.md`, non suivi par Git.
  - `backend/CLAUDE.md` : ajout des deux règles sur les quiz et le catalogue MDX, présentes seulement dans `backend/AGENTS.md`.
  - `.claude/README.md` : reprise des commandes du guide Codex pour la base, l'empreinte OpenAPI, les worktrees et la relecture du diff.
  - Renvois corrigés vers `CLAUDE.md` ou `.claude/README.md` : `CLAUDE.md`, `.claude/agents/*.md`, `README.md`, `docs/README.md`, `docs/context-bootstrap.md`, `scripts/context-report.ps1` et un commentaire de `backend/workers/tests/architecture/dependencies_test.go`.
- **Décisions.** Les `CLAUDE.md` sont désormais la seule source des consignes. Les entrées passées du journal et les audits datés gardent leurs mentions d'origine. Les copies de travail sous `.tmp/` ne sont pas modifiées.
- **Vérifications.** Contenu des `AGENTS.md` comparé à celui des `CLAUDE.md` avant suppression, puis recherche des renvois restants. `context-report.ps1` et les tests Go n'ont pas été exécutés.

## 2026-12-27T00:53:00+01:00 — Refaire le thème du frontend (Claude)

- **Raison.** Demande du mainteneur : le thème violet « fait très IA ». Il veut un thème proche de l'application Claude Code.
- **Fichiers.** `frontend/src/index.css`, `frontend/src/components/ui/`, l'atelier (`frontend/src/playgrounds/`), les composants de leçon et de quiz (`frontend/src/features/{course-reader,quiz}/components/`), `frontend/docs/{architecture,ui-audit}.md`.
- **Décisions.**
  - Fonds neutres chauds, surfaces plates, boutons encre. Dégradé, ombres de cartes, avatars et icônes en pastille retirés.
  - Nouveau token `brand` (argile), réservé au logo, à l'envoi, à la progression et à l'étape active. Le logo et la marque Claude ne sont pas repris.
  - L'atelier passe à une barre latérale, avec une seule colonne de lecture. Les exemples de demande rejoignent le fil et le parcours devient un panneau.
  - Le code suit le thème clair ou sombre par des tokens `code-*`, à la place du fond toujours noir.
  - Aucune dépendance ajoutée. Police Geist conservée.
- **Vérifications.** TypeScript, ESLint, Prettier et build verts, 84 tests Vitest, 27 tests Playwright avec Axe sur mobile, tablette et bureau. Tests non modifiés. Captures relues dans les deux thèmes.
- **Limites.** Playwright a tourné avec le Chromium déjà installé dans l'environnement, pas la version épinglée. L'écran de connexion n'a été vérifié que par les tests, sans relecture visuelle.

## 2026-12-27T23:49:22+01:00 — Poser le socle du site : session, menu et routes (Claude)

- **Raison.** Demande du mainteneur : finaliser le frontend selon le plan et la maquette validés. Phase 1 sur 6.
- **Fichiers.** `frontend/src/app/router.ts`, `frontend/src/routes/` (`layout/`, `my-courses.tsx`, qui remplace `home.tsx`, `session-return.tsx`, `not-found.tsx`), `frontend/src/features/authentication/`, `frontend/src/shared/{api/api-client.ts,lib/use-page-title.ts}`, `frontend/src/components/ui/sheet.tsx`, les transports de `frontend/src/features/*/api/` et de l'atelier, `frontend/tests/e2e/`, `frontend/index.html`.
- **Décisions.**
  - Les pages vivent sous une seule session. Un cache TanStack Query est créé par utilisateur et disparaît à la déconnexion.
  - Les erreurs se lisent par le champ `code` de l'API avant le statut HTTP.
  - Un 401 en cours d'usage ouvre un écran « Ta session a expiré ». La connexion ramène à la page demandée, gardée dans l'état OIDC et limitée à cette application.
  - Une panne de l'API pendant un renouvellement de jeton ne ferme plus la page ouverte.
  - En local, `/` ouvre le site quand Cognito est configuré, l'atelier sinon.
- **Vérifications.** TypeScript, ESLint, Prettier, 90 tests Vitest et 33 tests Playwright sur mobile, tablette et bureau.
- **Limites.** « Mes formations » n'affiche encore que son titre.

## 2026-12-27T23:56:13+01:00 — Ajouter les pages formation, leçon et quiz (Claude)

- **Raison.** Phase 2 du plan de finalisation du frontend.
- **Fichiers.** `frontend/src/routes/course/` (présentation, lecteur, leçon, quiz), `frontend/src/routes/{problem,failure}.tsx`, `frontend/src/routes/layout/`, `frontend/src/app/router.ts`, `frontend/src/features/{course-reader,quiz}/`, `frontend/src/features/generation/model/labels.ts`, `frontend/src/components/ui/{progress,alert-dialog}.tsx`, `frontend/tests/e2e/product-course.spec.ts`.
- **Décisions.**
  - Chaque leçon et chaque quiz a son adresse. Le sommaire reçoit de l'appelant l'élément qui ouvre une cible : un lien dans le site, un bouton dans l'atelier.
  - La prochaine étape suit l'ordre de lecture et lit les états calculés par l'API, sans les recalculer.
  - Une leçon sans contenu distingue « en cours d'écriture » et « n'a pas pu être écrite », selon l'état de la formation.
  - Quitter un quiz commencé demande une confirmation, car les réponses ne sont pas enregistrées avant l'envoi.
  - Le lecteur MDX et Mermaid ne se chargent qu'avec une leçon.
- **Vérifications.** TypeScript, ESLint, 93 tests Vitest, 48 tests Playwright avec Axe sur mobile, tablette et bureau, avec une API simulée.
- **Limites.** Les leçons affichées en Markdown simple ne sont encore signalées que dans la console.

## 2026-12-28T00:08:35+01:00 — Créer une demande et suivre sa génération (Claude)

- **Raison.** Phase 3 du plan de finalisation du frontend, avec les trois ajouts à l'API validés par le mainteneur.
- **Fichiers.**
  - API : `backend/api/src/main/java/com/courseai/api/{catalog,generation}/`, `backend/api/src/main/resources/static/openapi.json`, `CatalogQueryTests`.
  - Frontend : `frontend/src/features/generation/`, déplacée depuis `frontend/src/playgrounds/generation/`, `frontend/src/routes/generation/`, `frontend/src/routes/layout/`, `frontend/src/shared/api/`, l'atelier, `frontend/tests/e2e/`.
- **Décisions.**
  - `GET /api/generations/{requestID}/status` renvoie `initialUserPrompt`, pour réafficher la demande à son adresse.
  - `GET /api/courses` renvoie `progressPercent`. La règle est écrite une seule fois, en SQL, et sert aussi au détail d'une formation.
  - `POST /api/lessons/{lessonID}/markdown-fallbacks` compte les leçons dont le navigateur refuse le MDX (`courseai.lesson_mdx.fallbacks`).
  - La page d'une demande suit seulement l'état donné par l'API. Le fil de discussion gardé en mémoire disparaît, car il se perdait au rechargement.
  - Un seul bouton relance toutes les opérations que l'API déclare relançables. Une panne à réparer par l'exploitant ne propose pas de relance.
  - Annuler une demande demande une confirmation, absente de la maquette, car l'action est définitive.
  - L'atelier utilise les mêmes écrans que le site, avec une API simulée.
- **Vérifications.** 73 tests Maven avec Java 25 et PostgreSQL 18.3, TypeScript, ESLint, Prettier, 97 tests Vitest, 60 tests Playwright avec Axe sur trois tailles d'écran.
- **Limites.** Le signalement des leçons en Markdown simple n'est pas encore envoyé par le site. Les tests navigateur utilisent une API simulée.

## 2026-12-28T00:14:25+01:00 — Lister, chercher et supprimer ses formations (Claude)

- **Raison.** Phase 4 du plan de finalisation du frontend.
- **Fichiers.** `frontend/src/features/catalog/`, `frontend/src/features/generation/` (demandes en préparation, suppression), `frontend/src/routes/{my-courses,course-link}.tsx`, `frontend/src/routes/course/overview.tsx`, `frontend/src/app/router.ts`, `frontend/src/shared/api/query-keys.ts`, `frontend/tests/e2e/`.
- **Décisions.**
  - La recherche, le filtre, le tri et la page vivent dans l'adresse. Le retour arrière et le partage les gardent.
  - Une formation en cours d'écriture apparaît avec les demandes et non une seconde fois dans la liste. Une recherche la montre quand même.
  - Une demande en échec sans formation reste visible, avec sa relance et sa suppression. Une demande annulée ou hors périmètre n'est plus listée.
  - La suppression demande une confirmation et garde la fenêtre ouverte si l'API refuse.
  - Une formation incomplète mène à la page de sa génération.
- **Vérifications.** TypeScript, ESLint, Prettier, 101 tests Vitest, 45 tests Playwright des pages du site avec Axe. Captures de toutes les pages relues, bureau en clair et mobile en sombre.
- **Limites.** Les demandes affichées sont cherchées parmi les 100 plus récentes.

## 2026-12-28T00:33:35+01:00 — Vérifier le site en conditions réelles et réactiver la CI (Claude)

- **Raison.** Phases 5 et 6 du plan de finalisation du frontend, puis demande du mainteneur de réactiver la CI.
- **Fichiers.** `frontend/src/features/course-reader/api/course-api.ts`, `frontend/src/routes/course/lesson.tsx`, `frontend/src/components/ui/{button,badge}.tsx`, `frontend/package.json`, `frontend/playwright.config.ts`, `frontend/tests/e2e/`, `frontend/{README,CLAUDE,docs/architecture}.md`, `backend/README.md`, `backend/infrastructure/terraform/{main.tf,modules/distribution/main.tf,tests/environment.tftest.hcl}`, `.github/workflows/`. Suppression du dossier vide `frontend/src/features/progress/`.
- **Décisions.**
  - La page de leçon signale à l'API une leçon affichée en Markdown simple. Un signalement perdu ne gêne pas la lecture.
  - CloudFront envoie une politique de sécurité du contenu. Elle remplace la politique gérée d'AWS et en reprend les en-têtes. Les styles en ligne restent permis pour Mermaid.
  - Huit dépendances inutilisées et un plugin sont retirés, les versions vulnérables sont mises à jour. Vite 8.4 refuse deux serveurs par projet : les tests, qui en lancent deux, passent `--bypass-lock`.
  - Axe contrôle les pages dans les deux thèmes. Le bouton rouge en sombre manquait de contraste et utilise la couleur de texte du thème.
  - La CI se lance de nouveau à chaque envoi et pull request qui touche le code concerné.
- **Vérifications.** Parcours complet dans un navigateur avec le build de production, la politique de sécurité, la vraie API, PostgreSQL 18.3, le worker Go avec un modèle simulé et une file SQS locale : demande, questionnaire, rechargement, brief, leçon en échec relancée, lecture, quiz raté puis réussi, formation terminée, suppression, annulation, limite de demandes. Un second compte ne voit rien du premier. TypeScript, ESLint, Prettier, 101 tests Vitest, 75 tests Playwright, 6 tests Terraform 1.17.3.
- **Limites.** Non essayés : une vraie connexion Cognito, une génération avec OpenAI et un déploiement AWS. Il reste 5 alertes npm, 3 modérées sur Vitest (outil de test) et 2 faibles sur KaTeX, corrigées seulement par Mermaid 13.

## 2026-12-28T00:45:28+01:00 — Corriger les vulnérabilités Go trouvées par la CI (Claude)

- **Raison.** Le premier passage de la CI réactivée signale 6 vulnérabilités de la bibliothèque standard de Go 1.27.4.
- **Fichiers.** `backend/workers/{go.mod,go.sum,Dockerfile}`.
- **Décisions.** Passage à Go 1.27.5 et `golang.org/x/net` 0.64.0, les versions corrigées indiquées par `govulncheck`.
- **Vérifications.** `go vet`, tous les tests du worker, et le détecteur d'accès concurrents sur les deux paquets de la CI.
- **Limites.** `govulncheck` et l'image Docker sont vérifiés par la CI, pas localement.
