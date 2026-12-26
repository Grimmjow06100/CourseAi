# Sous-agents Claude Code de Course AI

Les consignes communes sont dans le [CLAUDE.md](../CLAUDE.md) de la racine, celles
de chaque composant dans `backend/CLAUDE.md` et `frontend/CLAUDE.md`. Claude Code
charge les profils Markdown de ce dépôt depuis `.claude/agents/`.

| Profil Claude Code | Responsabilité |
| --- | --- |
| [`course-ai-backend`](agents/course-ai-backend.md) | API Spring, worker Go, PostgreSQL, Flyway et contrat OpenAPI |
| [`course-ai-frontend`](agents/course-ai-frontend.md) | Composants React, intégration API et tests UI |
| [`course-ai-platform`](agents/course-ai-platform.md) | CI/CD, conteneurs et préparation cloud |
| [`course-ai-reviewer`](agents/course-ai-reviewer.md) | Revue du diff intégré avec les outils de lecture |

## Déléguer un lot

Donne à chaque sous-agent le commit de base, les modifications locales
préexistantes, les fichiers attribués, le résultat observable et les
vérifications attendues. Un seul sous-agent écrit dans un fichier à la fois.
L’agent principal assemble les lots et consigne leurs passations horodatées
dans le [journal IA](../docs/ai-change-log.md).

Relever la base depuis la racine avant de déléguer :

```powershell
git rev-parse HEAD
git status --short --untracked-files=all
```

Pour un changement HTTP, le backend transmet les routes et champs touchés,
les erreurs et l’empreinte SHA-256 du fichier OpenAPI. Le frontend vérifie
cette empreinte avant de régénérer et de relire ses types. Le reviewer
intervient sur le diff intégré.

```powershell
# Depuis la racine : empreinte du contrat
Get-FileHash backend/api/src/main/resources/static/openapi.json -Algorithm SHA256

# Depuis frontend/, une fois l’empreinte confirmée
npm run api:generate
git diff -- src/shared/api/schema.gen.ts
```

Sur le commit intégré, `npm run api:check` vérifie que les types versionnés sont
reproductibles.

## Isoler des lots indépendants

Pour des lots qui nécessitent des copies distinctes, créer un worktree depuis le
commit de départ convenu. Ce commit doit contenir les prérequis de chaque lot :
les modifications locales et les fichiers non suivis restent dans la copie de départ.

```powershell
$base = git rev-parse HEAD # Depuis le commit de départ convenu
git worktree add -b claude/lot-separe ../course-ai-lot-separe $base
```

## Transmettre le diff au reviewer

Le reviewer dispose de `Read`, `Grep` et `Glob`. L’agent principal lui fournit
le diff contre la base convenue dans la délégation ou dans un fichier texte
local accessible au reviewer. Il transmet aussi les chemins des nouveaux
fichiers, les vérifications déjà réalisées et le comportement attendu. Le
reviewer rend ses constats avec le fichier, la ligne, le scénario et l’impact.

```powershell
# $base contient le commit de départ
git diff --name-status $base
git diff --check $base
git status --short --untracked-files=all
```

Exemple de demande dans Claude Code :

> Demande à `course-ai-backend` de préparer le contrat OpenAPI, puis transmets
> son empreinte à `course-ai-frontend` pour régénérer les types. Confie ensuite
> le diff intégré à `course-ai-reviewer` et synthétise les résultats.
