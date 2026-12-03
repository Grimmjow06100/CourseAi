# Sous-agents de Course AI

Les profils TOML de ce dossier contiennent les consignes propres à chaque
rôle. Les règles communes du dépôt viennent d'[AGENTS.md](../../AGENTS.md).
Ce guide décrit la délégation et les passations entre profils.

| Profil Codex | Mission | Périmètre d'écriture |
|---|---|---|
| [`course_ai_backend`](course_ai_backend.toml) | Domaine Go, API, worker et PostgreSQL | Fichiers assignés sous `backend/`, OpenAPI compris |
| [`course_ai_frontend`](course_ai_frontend.toml) | SPA, état serveur, accessibilité et tests UI | Fichiers assignés sous `frontend/` |
| [`course_ai_platform`](course_ai_platform.toml) | CI/CD, conteneurs et préparation cloud | Fichiers d'infrastructure et de livraison assignés |
| [`course_ai_reviewer`](course_ai_reviewer.toml) | Revue indépendante du diff et de sa couverture | Session en lecture seule |

## Collaboration

### 1. Préparer chaque délégation

L'agent principal choisit les profils après avoir lu la demande, les
instructions du dépôt et le diff existant. Il relève la base depuis la racine.

```powershell
git rev-parse HEAD
git status --short --untracked-files=all
```

Chaque sous-agent reçoit le commit de départ, les modifications locales
préexistantes qui concernent son lot, les fichiers qu'il peut modifier, le
contrat attendu et les dépendances entre lots. L'agent principal précise les
vérifications attendues et un critère de réussite observable, par exemple
l'apparition d'un champ optionnel dans le type régénéré et la réussite du test
qui le consomme.

### 2. Transmettre une version précise d'OpenAPI

L'agent backend transmet le chemin du contrat prêt à consommer, les routes et
champs modifiés, les statuts d'erreur concernés et l'empreinte SHA-256. L'agent
frontend peut avancer sur les parties indépendantes. Avant de régénérer les
types, il recalcule l'empreinte depuis la racine et vérifie qu'elle correspond
à celle reçue.

```powershell
Get-FileHash backend/internal/infrastructure/http/apidocs/openapi.json -Algorithm SHA256
```

Depuis `frontend/`, une fois l'empreinte confirmée, il régénère les types et
examine le diff pour vérifier que le résultat correspond au contrat transmis.

```powershell
npm run api:generate
git diff -- src/shared/api/schema.gen.ts
```

L'agent principal arbitre les écarts. Sur le commit intégré, `npm run api:check`
vérifie que les types versionnés sont reproductibles.

### 3. Organiser les lots qui se chevauchent

Un seul agent écrit dans un fichier à la fois dans la copie partagée, y compris
pour les fichiers générés. Les agents signalent les chevauchements et l'agent
principal séquence les éditions concernées.

Pour des lots indépendants qui nécessitent des copies distinctes, il peut
créer un worktree depuis le commit de départ convenu. Ce commit doit contenir
les prérequis de chaque lot. Les modifications locales présentes dans la copie
de départ, dont les fichiers non suivis, restent dans cette copie.

```powershell
$base = git rev-parse HEAD # Depuis le commit de départ convenu
git worktree add -b codex/lot-separe ../course-ai-lot-separe $base
```

### 4. Passer la main et relire le diff intégré

Chaque sous-agent transmet une passation horodatée avec son rôle, le motif, le
résultat, les fichiers touchés et leurs changements, les décisions et leurs
raisons, les commandes exécutées avec leurs résultats et les points ouverts.

L'agent principal assemble les lots et prépare une passation avec le commit
de base exact, le diff intégré, les modifications préexistantes pertinentes
et le comportement attendu.

Si la session d'implémentation autorise l'écriture, ouvrir une session Codex
distincte pour la revue. Depuis la racine de la copie à relire, la commande
suivante lance une session en lecture seule sans demande d'élévation.

```powershell
codex --sandbox read-only --ask-for-approval never
```

Transmettre la passation dans cette session et demander une revue par
`course_ai_reviewer`. Le sous-agent hérite des permissions de cette session.
Le profil reviewer précise la mission, tandis que le sandbox protège contre
les écritures locales.
[Permissions des sous-agents Codex](https://learn.chatgpt.com/docs/agent-configuration/subagents#approvals-and-sandbox-controls)

Utiliser une copie accessible en lecture qui contient le diff à examiner,
sans secrets de production ni connecteurs d'écriture inutiles. Un `.env`
ignoré par Git reste lisible si la session a accès au fichier. Pour comprendre
la configuration, consulter les fichiers d'exemple.

Le reviewer utilise la base communiquée et repère aussi les nouveaux fichiers
non suivis, qui ne figurent pas dans le diff Git.

```powershell
# $base contient le commit de départ communiqué au reviewer
git diff --name-status $base
git diff --check $base
git status --short --untracked-files=all
```

Le reviewer rend les constats par priorité, avec le fichier, la ligne, le
scénario et l'impact. L'agent principal traite les constats dans la session
d'implémentation, vérifie l'intégration, attribue chaque lot à son auteur dans
le [journal des changements IA](../../docs/ai-change-log.md) et rend compte du
résultat.

## Exemple de demande

> Vérifie en parallèle comment l'API expose les reprises de génération et
> comment l'interface les affiche. Demande à `course_ai_backend` et
> `course_ai_frontend` d'examiner leurs périmètres en lecture seule. Synthétise
> les écarts avec les chemins de fichiers et les scénarios à tester.

Les noms et le format des profils suivent la
[documentation officielle des sous-agents](https://learn.chatgpt.com/docs/agent-configuration/subagents#custom-agents).
