# Sous-agents Claude Code de Course AI

Chaque `CLAUDE.md` est une copie du `AGENTS.md` de son dossier (racine, `backend/`, `frontend/`) : modifier les deux ensemble. Claude Code charge les profils
Markdown de ce dépôt depuis `.claude/agents/`. Le
[guide de collaboration](../.codex/agents/README.md) détaille la préparation
des lots, la validation du contrat OpenAPI et l’organisation des worktrees.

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

Pour un changement HTTP, le backend transmet les routes et champs touchés,
les erreurs et l’empreinte SHA-256 du fichier OpenAPI. Le frontend vérifie
cette empreinte avant de régénérer et de relire ses types. Le reviewer
intervient sur le diff intégré.

## Transmettre le diff au reviewer

Le reviewer dispose de `Read`, `Grep` et `Glob`. L’agent principal lui fournit
le diff contre la base convenue dans la délégation ou dans un fichier texte
local accessible au reviewer. Il transmet aussi les chemins des nouveaux
fichiers, les vérifications déjà réalisées et le comportement attendu. Le
reviewer rend ses constats avec le fichier, la ligne, le scénario et l’impact.

Exemple de demande dans Claude Code :

> Demande à `course-ai-backend` de préparer le contrat OpenAPI, puis transmets
> son empreinte à `course-ai-frontend` pour régénérer les types. Confie ensuite
> le diff intégré à `course-ai-reviewer` et synthétise les résultats.
