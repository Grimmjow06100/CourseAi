# Documentation Course AI

Ce dossier est le point d'entrée documentaire du dépôt. Il sépare les règles
actuelles, les contrats exécutables et les rapports historiques afin qu'une
reprise humaine ou automatisée ne confonde pas une ancienne décision avec
l'état du code.

## Reprise rapide

Lire dans cet ordre avant toute modification :

1. [`AGENTS.md`](../AGENTS.md) pour les règles de contribution et de
   vérification.
2. [`context-bootstrap.md`](context-bootstrap.md) pour la carte du système,
   les invariants et le protocole de reprise.
3. Le statut Git, le diff en cours et le
   [journal des changements IA](ai-change-log.md) pour comprendre le travail
   local, les changements récents et leurs raisons.
4. [`backend/docs/architecture.md`](../backend/docs/architecture.md) ou
   [`frontend/docs/architecture.md`](../frontend/docs/architecture.md) selon
   le périmètre.
5. [`cloud-native-baseline.md`](cloud-native-baseline.md) avant tout travail
   d'infrastructure, d'identité ou de migration cloud.

Le rapport de contexte reproductible ne lit aucune valeur de fichier `.env` :

```powershell
./scripts/context-report.ps1
```

## Sources de vérité

En cas de contradiction, utiliser la source la plus haute dans ce tableau et
vérifier le comportement par un test ciblé.

| Sujet | Source de vérité | Complément |
|---|---|---|
| Règles de contribution | `AGENTS.md`, puis le `AGENTS.md` du sous-arbre | Aucun audit daté ne les remplace |
| Comportement métier | `backend/internal/domain`, `backend/internal/application/services` et leurs tests | Architecture backend |
| Routes et DTO HTTP | `backend/internal/delivery/http/apidocs/openapi.json` | Router et tests de couverture OpenAPI |
| Schéma PostgreSQL | Migrations Goose, dans l'ordre | Requêtes sqlc et code généré |
| Configuration | `backend/internal/config` et les schémas Zod frontend | Fichiers `.env.example` pour l'inventaire |
| Dépendances backend | `backend/go.mod` | `go.sum` verrouille les versions transitives |
| Dépendances frontend | `frontend/package.json` et `package-lock.json` | Node est fixé par `.nvmrc`/`engines` |
| Architecture de code | Documents `docs/architecture.md` des composants | Gardes d'architecture Go et ESLint |
| Livraison actuelle | Dockerfile, fichiers Railway/Vercel et workflows CI | Les guides de déploiement décrivent l'exploitation |
| État d'un environnement distant | Console, logs, métriques et smoke tests de cet environnement | Le dépôt seul ne prouve pas l'état de production |

## Collaboration entre agents

Les profils Codex et les règles communes de délégation sont réunis dans le
[guide de collaboration](../.codex/agents/README.md). Le
[guide Claude Code](../.claude/README.md) décrit les profils équivalents et la
passation au reviewer Claude.

## Documents normatifs ou maintenus

- [`context-bootstrap.md`](context-bootstrap.md) : reprise, topologie,
  invariants, commandes et passation.
- [`cloud-native-baseline.md`](cloud-native-baseline.md) : état vérifié avant
  migration, inconnues, garde-fous et portes de décision.
- [`ai-change-log.md`](ai-change-log.md) détaille les interventions IA
  horodatées, les décisions et les fichiers concernés.
- [`backend/docs/architecture.md`](../backend/docs/architecture.md) :
  dépendances, flux de génération et persistance.
- [`backend/docs/api-worker-deployment.md`](../backend/docs/api-worker-deployment.md) :
  séparation des processus et des secrets.
- [`frontend/docs/architecture.md`](../frontend/docs/architecture.md) :
  routage, état serveur, auth et rendu.
- [`backend/README.md`](../backend/README.md) et
  [`frontend/README.md`](../frontend/README.md) : exécution locale et commandes.

## Rapports historiques

Les fichiers datés dans `docs/`, `backend/docs/` et `frontend/docs/`
expliquent des audits, incidents ou livraisons passés. Ils restent utiles pour
la causalité et les régressions, mais leur inventaire de routes, leurs comptes
de tests et leurs limites ne doivent pas être extrapolés à l'état présent.

La baseline cloud versionnée distingue les propositions, les décisions à
valider et les états d'environnement à vérifier.

## Règle de maintenance

Mettre à jour :

- le document d'architecture propriétaire lorsqu'une responsabilité ou une
  direction de dépendance change ;
- OpenAPI puis les types frontend lorsqu'un contrat HTTP change ;
- la baseline cloud lorsqu'une porte de migration est décidée ou validée ;
- le journal IA après chaque lot de changements ou décision, même si le
  travail reste en cours.

Ne pas réécrire un audit daté pour refléter le présent. Ajouter un nouveau
rapport ou corriger le document normatif concerné.
