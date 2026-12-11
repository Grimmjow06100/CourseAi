# Architecture du frontend

`src/main.tsx` monte l’atelier de composants de façon autonome en développement
quand les variables d’identité sont vides. Avec un client Cognito configuré,
la frontière de session dans `src/features/authentication/` traite le retour
OIDC avec PKCE et vérifie le jeton d’accès par `GET /api/session` avant
d’afficher l’atelier. L’application peut ainsi tester la connexion tout en
continuant à développer les composants avec des données locales.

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

`src/features/generation/` possède le dialogue, le questionnaire et les
adaptateurs API et mock. L’atelier choisit la source et isole un cache
TanStack Query par conversation. Le mode mock fonctionne en développement
sans session. Le mode API reçoit le jeton de la session vérifiée.

La création transmet une clé d’idempotence. L’API détermine ensuite la
prochaine action. Le chat présente les questions applicables une par une,
puis envoie les réponses du tour avec l’identifiant du questionnaire et
la version des spécifications. La confirmation du brief lance la génération.
Les requêtes de statut et de résultat utilisent les types OpenAPI. Le suivi
s’interrompt pendant les étapes qui attendent une action utilisateur et
reprend après l’envoi ou la confirmation.

## Responsabilités

| Emplacement           | Responsabilité                                                                                               |
| --------------------- | ------------------------------------------------------------------------------------------------------------ |
| `src/app/`            | Composition de l’atelier puis, lors de l’intégration, des providers, de la session et du cadre de navigation |
| `src/features/<nom>/` | Composants métier, interactions, formulaires, hooks et données de test de la fonctionnalité                  |
| `src/components/ui/`  | Primitives shadcn/ui ajoutées au fur et à mesure des besoins                                                 |
| `src/shared/`         | Utilitaires transverses et intégration API, dont `shared/api/schema.gen.ts` généré depuis OpenAPI            |
| `src/routes/`         | Composition des pages et validation des paramètres quand le routage sera introduit                           |
| `src/index.css`       | Tailwind, polices et tokens shadcn/ui                                                                        |

La garde ESLint contrôle les imports entre couches. `shared` et les primitives
UI restent indépendants des fonctionnalités, de l’application et des routes.
Une fonctionnalité n’importe ni `app` ni `routes`. Les dépendances de
fonctionnalités déjà autorisées sont `course-reader -> catalog -> generation`
et `course-reader -> generation`. Privilégier la composition depuis `app` ou
les routes pour assembler les fonctionnalités indépendantes.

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
3. Composer les écrans et activer TanStack Router derrière la frontière de
   session existante. Isoler le cache, les requêtes et les mutations par
   session. À la reprise du transport authentifié, préserver l’annulation,
   l’idempotence et la séparation des données privées.

## Vérification

Vitest et Testing Library vérifient le rendu et les interactions. Playwright
ouvre l’atelier aux largeurs de 390, 768 et 1440 pixels. Les contrôles CI
incluent la génération OpenAPI, TypeScript, ESLint, Prettier et le build Vite.

Les rapports de refonte et le guide Vercel de l’ancien client documentent
l’application précédente. Se référer au [README actuel](../README.md) pour
lancer l’atelier.
