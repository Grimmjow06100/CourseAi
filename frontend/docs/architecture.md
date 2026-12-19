# Architecture du frontend

Le point d’entrée `src/main.tsx` initialise les thèmes et monte TanStack Router.
Le [registre de routes](../src/app/router.ts) est défini dans le code, ce qui
permet d’ajouter conditionnellement la route de développement sans changer
un arbre de routes généré entre les builds.

Le playground existant vit dans `src/playgrounds/`. Son chargement est limité
au serveur Vite de développement sur `localhost`, `127.0.0.1` ou `[::1]`.
Le build et le serveur de preview de production omettent cette route.
En local, `/` redirige vers `/playground`. Les URL de retour Cognito existantes
restent prises en charge pour traiter la connexion et la déconnexion.
Le paramètre `source=mock` permet d’ouvrir l’atelier en mode simulé.

La feature `authentication/` traite le retour OIDC avec PKCE et vérifie le jeton
par `GET /api/session`. L’accueil produit est un point de composition derrière
la session Cognito. Les parcours métier utilisent le contrat OpenAPI de
l’API Java Spring Boot sous `backend/api/`. [Guide backend](../../backend/README.md)

## Apparence

Au démarrage, `src/shared/lib/theme-preference.ts` applique la préférence du
navigateur avant le rendu React. Le mode Système écoute
`prefers-color-scheme` et bascule la classe `dark` sur `<html>` quand
l’apparence du système change. Les modes Clair et Sombre fixent la palette
et la préférence est stockée localement.

Le sélecteur d’apparence compose le `NativeSelect` shadcn/ui dans
l’atelier et sur les écrans de session. Les tokens globaux de
`src/index.css` donnent une palette commune aux contrôles et aux cartes.
Les styles du chat définissent ses bulles, son défilement et sa progression.

## Primitives d’interface

`components.json` configure le style New York, les variables Tailwind
et l’alias vers `src/shared/lib/cn.ts`. Les primitives shadcn/ui issues du
registre New York v4 vivent dans `src/components/ui/`. Les écrans
composent les primitives avec leurs propres libellés, interactions et
données. La [cartographie de l’audit](ui-audit.md) détaille les usages.

## Chat de génération

`src/playgrounds/generation/` contient le dialogue expérimental existant,
le questionnaire et les adaptateurs API et mock. L’atelier choisit la source et isole un cache
TanStack Query par conversation. Le mode mock fonctionne en développement
sans session. Le mode API reçoit le jeton de la session vérifiée.

La création transmet une clé d’idempotence. L’API détermine ensuite la
prochaine action. Le chat présente les questions applicables une par une,
puis envoie les réponses du tour avec l’identifiant du questionnaire et
la version des spécifications. La confirmation du brief lance la génération.
Les requêtes de statut et de résultat utilisent les types OpenAPI. Le suivi
s’interrompt pendant les étapes qui attendent une action utilisateur et
reprend après l’envoi ou la confirmation.

## Architecture par fonctionnalité

```text
src/
├── app/
├── routes/
├── features/
│   ├── authentication/
│   ├── generation/
│   ├── catalog/
│   ├── course-reader/
│   ├── quiz/
│   └── progress/
├── components/ui/
├── shared/
└── playgrounds/
```

Les mêmes quatre couches sont disponibles dans chaque feature.

| Couche        | Responsabilité                                                        | Dépendances autorisées dans la feature |
| ------------- | --------------------------------------------------------------------- | -------------------------------------- |
| `model/`      | Types, schémas Zod, règles et transformations pures                   | `model/`                               |
| `api/`        | Transport OpenAPI, adaptateurs et mapping des données                 | `model/`, `api/`                       |
| `hooks/`      | Orchestration des interactions, requêtes TanStack Query et mutations  | `model/`, `api/`, `hooks/`             |
| `components/` | Présentation React et formulaires, utilisant les primitives shadcn/ui | `model/`, `hooks/`, `components/`      |

Les tests sont colocalisés avec le code testé. Les dossiers encore vides
contiennent un `.gitkeep` pour transmettre la structure via Git. Les futures
features sont à compléter au fur et à mesure de la validation des composants.

| Feature          | Périmètre                                                                |
| ---------------- | ------------------------------------------------------------------------ |
| `authentication` | Identité, validation de session et connexion Cognito                     |
| `generation`     | Chat de demande, questionnaire de spécification, brief et suivi des jobs |
| `catalog`        | Recherche, liste et gestion des formations                               |
| `course-reader`  | Affichage des formations, modules et leçons                              |
| `quiz`           | Quiz pédagogiques, exercices et corrections                              |
| `progress`       | Progression du parcours et complétion des leçons                         |

`app/` assemble le routeur et les providers. `routes/` compose les pages.
`shared/` expose les utilitaires et les types HTTP générés, et
`components/ui/` contient les primitives réutilisables. `playgrounds/` est
l’atelier expérimental isolé. Le code produit peut réutiliser les composants
de ses features selon les dépendances autorisées.

La garde ESLint vérifie la direction des imports, notamment les imports relatifs,
les alias et les réexports. Les dépendances entre features restent explicites
avec `course-reader -> catalog -> generation` et
`course-reader -> generation`. Les autres interactions se composent
depuis les routes. Seul le registre du routeur charge dynamiquement la
route dédiée aux playgrounds.

## Ordre de reprise

1. Développer le chat, le quiz et l’affichage d’une formation comme composants
   autonomes. Garder les états d’interaction locaux, passer données et actions
   en props quand le composant peut ainsi être exercé avec des fixtures, et
   tester les interactions dans la fonctionnalité qui en est propriétaire.
2. Une fois les composants validés, ajouter les adaptateurs nécessaires à leur
   intégration. OpenAPI définit le contrat HTTP. TanStack Query porte l’état
   serveur, React Hook Form et Zod couvrent les formulaires et leur validation
   selon les besoins. Le backend reste l’autorité sur les statuts, les
   autorisations et la progression persistée.
3. Composer les écrans dans les routes TanStack Router derrière la frontière de
   session existante. Isoler le cache, les requêtes et les mutations par
   session. À la reprise du transport authentifié, préserver l’annulation,
   l’idempotence et la séparation des données privées.

## Vérification

Vitest et Testing Library vérifient le rendu et les interactions. Playwright
ouvre l’atelier aux largeurs de 390, 768 et 1440 pixels. Les contrôles CI
incluent TypeScript, ESLint, Prettier et le build Vite. La CI vérifie aussi
le contrat OpenAPI avec `npm run api:check`.

Les rapports de refonte documentent l’application précédente. Le
[README actuel](../README.md) décrit le lancement de l’atelier.
