# Architecture du frontend

Le point d’entrée `src/main.tsx` initialise les thèmes et monte TanStack Router.
Le [registre de routes](../src/app/router.ts) est défini dans le code, ce qui
permet d’ajouter conditionnellement la route de développement sans changer
un arbre de routes généré entre les builds.

Les pages produit :

| Adresse                    | Page                                                   |
| -------------------------- | ------------------------------------------------------ |
| `/`                        | Mes formations : demandes en cours, recherche, filtres |
| `/generate`                | Nouvelle demande                                       |
| `/generations/:id`         | Questionnaire, brief, suivi et relance d’une demande   |
| `/courses/:id`             | Présentation et sommaire d’une formation               |
| `/courses/:id/lessons/:id` | Leçon                                                  |
| `/courses/:id/quizzes/:id` | Quiz de leçon, de module ou final                      |
| `/callback`, `/logout`     | Retours Cognito                                        |

`routes/product.tsx` place ces pages derrière la session. Il attend que
`GET /api/session` ait vérifié le jeton, puis fournit aux pages les transports
API créés avec ce jeton. Les clés de cache portent l’identité de l’apprenant.

L’atelier vit dans `src/playgrounds/`, à `/playground`. Son chargement est limité
au serveur Vite de développement sur `localhost`, `127.0.0.1` ou `[::1]`.
Le build et le serveur de preview de production omettent cette route.

Les parcours métier utilisent le contrat OpenAPI de l’API Java Spring Boot
sous `backend/api/`. [Guide backend](../../backend/README.md)

## Apparence

Au démarrage, `src/shared/lib/theme-preference.ts` applique la préférence du
navigateur avant le rendu React. Le mode Système écoute
`prefers-color-scheme` et bascule la classe `dark` sur `<html>` quand
l’apparence du système change. Les modes Clair et Sombre fixent la palette
et la préférence est stockée localement.

Le sélecteur d’apparence compose le `NativeSelect` shadcn/ui dans
l’atelier et sur les écrans de session. Les tokens globaux de
`src/index.css` donnent une palette commune aux contrôles et aux cartes.
Le thème suit les codes de l’application Claude Code : fonds neutres chauds,
surfaces plates, boutons encre et texte sur une seule colonne. Le token `brand`
(argile) est réservé au logo, à l’envoi, à la progression et à l’étape active. Les
tokens `code-*` colorent le code dans les deux thèmes.

La navigation est une barre latérale, qui devient un bandeau avec un menu sous
64 rem. L’assistant écrit directement sur la page et seule la demande de
l’apprenant a une bulle.

## Primitives d’interface

`components.json` configure le style New York, les variables Tailwind
et l’alias vers `src/shared/lib/cn.ts`. Les primitives shadcn/ui issues du
registre New York v4 vivent dans `src/components/ui/`. Les écrans
composent les primitives avec leurs propres libellés, interactions et
données. La [cartographie de l’audit](ui-audit.md) détaille les usages.

## Génération d’une formation

`features/generation/` porte la demande du premier message à la formation prête.
L’API décide de l’étape et l’adresse porte l’identifiant de la demande : un
rechargement ou un autre appareil reprend au même endroit.

La création transmet une clé d’idempotence, réutilisée quand la réponse s’est
perdue. Le questionnaire présente les questions applicables une par une, puis
envoie toutes les réponses en une fois avec la version des spécifications. Le
brief indique l’origine des champs déduits et permet de corriger les champs
fermés. Sa confirmation lance la génération. Une demande non confirmée peut
être annulée, et une génération en échec peut être relancée.

Le suivi s’interrompt pendant les étapes qui attendent l’apprenant et reprend
après sa réponse. `features/catalog/` affiche les demandes en cours au-dessus
des formations.

## Lecteur, leçons MDX et quiz

`features/course-reader/` affiche le sommaire, les leçons et les verrous
calculés par l’API. Le MDX est lu comme un arbre et n’est jamais évalué.
`model/mdx-guard.ts` refuse les imports, les expressions et les composants
absents du catalogue, puis une liste autorisée tirée du même catalogue
nettoie l’arbre. Une leçon refusée s’affiche en Markdown simple et le
composant appelle `onFallback`. La page de leçon le signale à l’API, qui
compte ces cas dans la métrique `courseai.lesson_mdx.fallbacks`. `components/mdx/registry.ts` relie chaque
composant du catalogue à son rendu, construit sur shadcn/ui.

`features/quiz/` présente les questions, envoie une tentative et affiche la
correction de l’API : bonne réponse, explication et leçon à revoir. Les
options sont mélangées à chaque lecture, donc le quiz n’est pas rechargé
pendant une tentative.

Les deux features ne dépendent pas l’une de l’autre : les pages de
`src/routes/course/` et l’atelier les composent. Les tests et l’atelier lisent les leçons
d’exemple du worker, dossier autorisé par `server.fs.allow` dans les
configurations Vite et Vitest.

`shared/api/api-client.ts` porte le client OpenAPI, les délais et la lecture
des erreurs. `shared/api/query-keys.ts` porte les clés de cache.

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
│   └── quiz/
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

Les tests sont colocalisés avec le code testé.

| Feature          | Périmètre                                                        |
| ---------------- | ---------------------------------------------------------------- |
| `authentication` | Identité, validation de session et connexion Cognito             |
| `generation`     | Demande, questionnaire, brief, suivi et relance d’une génération |
| `catalog`        | Recherche, liste et gestion des formations                       |
| `course-reader`  | Affichage des formations, modules et leçons                      |
| `quiz`           | Quiz de leçon, de module et final, corrections                   |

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

La progression vient de l’API (`progressPercent`, `completed`) et n’est jamais
recalculée dans le navigateur.

## Politique de sécurité du contenu

CloudFront envoie la politique définie dans
`backend/infrastructure/terraform/modules/distribution/`. La SPA exécute
seulement ses propres scripts et appelle seulement l’API et Cognito. Les styles
en ligne restent permis, car Mermaid en a besoin. Une nouvelle origine d’image, de police ou
d’appel réseau doit être ajoutée à cette politique.

## Vérification

Vitest et Testing Library vérifient le rendu et les interactions. Playwright
parcourt les pages produit avec une API simulée, et l’atelier, aux largeurs de 390, 768 et 1440 pixels. Les contrôles CI
incluent TypeScript, ESLint, Prettier et le build Vite. La CI vérifie aussi
le contrat OpenAPI avec `npm run api:check`.

Les rapports de refonte documentent l’application précédente. Le
[README actuel](../README.md) décrit le lancement de l’application.
