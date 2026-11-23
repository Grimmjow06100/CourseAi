# Course AI Frontend

Client React/Vite de Course AI. L'application permet de lancer une génération asynchrone, préciser progressivement ses besoins et confirmer son brief, consulter l'historique, parcourir ses formations et lire chaque leçon.

## Stack

- React 19, TypeScript strict et Vite
- TanStack Router et TanStack Query
- Clerk React
- Tailwind CSS v4 et shadcn/ui (Radix), polices Geist locales
- React Hook Form et Zod
- i18next (français et anglais)
- React Markdown, GFM, Prism et Mermaid
- Vitest, Testing Library, MSW et Playwright

## Prérequis

- Node.js 24.x (version alignée entre `.nvmrc`, `package.json` et la CI)
- le backend Course AI sur `http://localhost:8080`
- une application Clerk avec une publishable key

## Installation

```powershell
cd frontend
Copy-Item .env.example .env.local
npm ci
npm run api:generate
npm run dev
```

Configurer `.env.local` :

```env
VITE_API_BASE_URL=http://localhost:8080
VITE_CLERK_PUBLISHABLE_KEY=pk_test_xxx
VITE_E2E_MODE=false
```

Ne jamais activer `VITE_E2E_MODE` hors des tests Playwright locaux. Ce mode est aussi conditionné à `import.meta.env.DEV` et n'est pas utilisable dans un build de production.

Dans Clerk, autoriser `http://localhost:5173`. Dans le backend, inclure cette origine dans `CLERK_AUTHORIZED_PARTIES` et `CORS_ALLOWED_ORIGINS`.

## Commandes

```powershell
npm run dev
npm run typecheck
npm run lint
npm run format:check
npm test
npm run build
npm run test:e2e
npm run api:generate
npm run api:check
```

`api:generate` produit `src/shared/api/schema.gen.ts` depuis l'OpenAPI Go. Ce fichier est généré et ne doit pas être modifié à la main.

## Parcours de génération

1. `POST /api/generations` reçoit uniquement le prompt et retourne `202`. Le frontend ouvre immédiatement `/generations/$requestId`.
2. `/status` pilote le parcours : analyse initiale, questionnaire, analyse des réponses, brief à confirmer puis génération. Le polling s'arrête dès qu'une action utilisateur est attendue ou qu'un état terminal est atteint.
3. `requirements.currentQuestionnaire` fournit chaque tour : choix unique ou multiple, texte, minutes de disponibilité/session, nombre et oui/non. Les dépendances masquent les questions non applicables ; leurs réponses sont exclues de l'envoi. Les valeurs des options sont transmises, jamais leurs libellés.
4. `/requirements/answers` reçoit `{ roundId, requirementsVersion, answers }`. Le serveur peut proposer un nouveau questionnaire. Le formulaire valide les contraintes avec Zod et garde les réponses uniquement pendant l'interaction.
5. Le brief structuré expose objectifs, niveaux, public, périmètre, organisation, pédagogie, environnement, évaluation, projet final et contraintes, ainsi que les informations manquantes, hypothèses, conflits et avertissements.
6. Une action explicite confirme `/requirements/confirm` avec **uniquement** `{ requirementsVersion }`. Aucun appel automatique à `/structure` : le backend lance l'architecture. Un conflit de version recharge le statut et exige une nouvelle action manuelle.
7. Le suivi affiche statuts, étapes, opérations et reprises autorisées, sans pourcentage artificiel. Hors périmètre, collecte épuisée/expirée, erreurs techniques et résultats partiels ont des états distincts.
8. Aucun champ ne demande une durée totale cible. Le backend calcule la durée du cours. `Course.progressPercent` reste réservé à la progression d'apprentissage.

Les contrôles navigateur couvrent deux tours, les six types de questions, la confirmation, les versions obsolètes et l'arrêt du polling sur mobile, tablette et desktop. Ils utilisent une API simulée ; effectuer aussi un parcours réel après livraison du backend et de ses workers.

## Déploiement Vercel

Suivre le [guide de mise en production](docs/vercel-deployment.md) : import du dépôt avec **Root Directory = `frontend`**, configuration Vercel, instance Clerk de production, API HTTPS, CORS et vérification des parcours réels. Le fichier `vercel.json` fixe Vite, `npm ci`, `npm run build`, `dist` et le routage SPA. Le modèle `.env.production.example` contient les trois variables publiques à renseigner.

### Contrôles avant publication

- Choisir `frontend` comme **Root Directory**, `npm run build` comme commande et `dist` comme dossier de sortie.
- Les variables sont publiques et intégrées au bundle : toute modification nécessite un nouveau déploiement. Ne jamais ajouter une clé secrète Clerk ou OpenAI dans une variable `VITE_*`.
- Le build valide la configuration avec Zod et refuse une API non HTTPS, une URL contenant `/api`, une clé Clerk factice ou `VITE_E2E_MODE=true`. Sur `VERCEL_ENV=production`, une clé `pk_live_*` est obligatoire. Les previews peuvent utiliser une instance Clerk de test avec les origines correspondantes. La validation de syntaxe ne vérifie pas l'existence de l'instance Clerk.
- `vercel.json` fournit le rewrite SPA, `nosniff`, une politique de référent et une CSP minimale interdisant l'intégration du frontend dans une iframe. Une CSP restrictive complète nécessite d'inventorier les domaines de l'instance Clerk réelle.
- Déployer d’abord le backend et les migrations jusqu’à 00015 (collecte progressive des besoins) ; suivre le [guide de livraison](../docs/site-refactor-release.md).
- Les tests Playwright utilisent un serveur dédié sur `4180`, deux workers et une API simulée. Ils ne valident pas les paramètres de votre instance Clerk, Railway ou Vercel.
- Avant ouverture publique : tester connexion/déconnexion et changement de compte avec Clerk réel, les liens profonds après rechargement, CORS, une génération complète et une relance après échec. Configurer aussi le suivi des erreurs frontend dans votre outil d'observabilité.

Voir [`docs/application-hardening.md`](docs/application-hardening.md) pour les corrections applicatives et les limites restantes.

Architecture et fonctionnement : [refonte shadcn/ui et suivi](docs/site-refactor.md).
