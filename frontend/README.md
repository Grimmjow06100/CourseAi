# Course AI Frontend

L’application permet de demander une formation, de suivre sa génération, de lire
ses leçons et de passer ses quiz. Les pages sont protégées par une session
Cognito vérifiée par l’API Spring Boot. Un atelier local présente les mêmes
composants avec des données de démonstration.

## Démarrer

Depuis `frontend/`, avec Node.js 24.x :

```powershell
npm ci
npm run dev
```

Ouvrir `http://localhost:5173/playground` pour l’atelier, qui fonctionne avec les
variables Cognito vides. L’application, à `http://localhost:5173/`, demande la
connexion Cognito décrite plus bas. Le build de production omet l’atelier.

## Apparence

Le menu en haut à droite propose **Système**, **Clair** et **Sombre** dans
l’atelier et sur les écrans de connexion de l’application. Le réglage
**Système**, sélectionné par défaut, suit les changements de ton système.
Le navigateur mémorise le choix.

## Playground du chat de génération

L’accueil de l’atelier permet de décrire une formation, de compléter le
questionnaire dans le dialogue, puis de valider le brief. Le chat suit la
génération et affiche un aperçu des modules une fois le résultat disponible.

- **Données mock.** Le scénario local couvre un questionnaire avec
  réponses conditionnelles, le brief à corriger et l’annulation. Un message
  contenant « sans question » passe directement au brief. Avec Cognito déjà configuré en
  développement, le lien « Ouvrir le playground en mode mock » sur
  l’écran de connexion ouvre le même atelier à `/playground?source=mock`.
  Pour la configuration HTTPS locale, l’adresse directe est
  `https://localhost:5173/playground?source=mock`.
- **API.** Après connexion Cognito et vérification de la session, l’atelier
  démarre en mode API. Lancer Spring et le worker Go avec l’émulateur SQS
  pour le parcours complet. [Guide backend](../backend/README.md)

« Nouvelle conversation » et le changement de source ouvrent un nouveau
fil local. L’API conserve les demandes de génération déjà acceptées.

## Playground du lecteur

« Lecteur », en haut de l’atelier, ouvre une formation d’exemple avec ses
leçons MDX, ses quiz et sa progression. En mode API, il ouvre la formation
générée depuis le chat.

## Connexion Cognito

Configurer un client d’application public avec le flux Authorization Code,
le scope `openid` et les URL exactes de retour et de déconnexion. Copier
`.env.example` vers `.env.local` et renseigner l’issuer, l’identifiant public
du client et l’URL du domaine de connexion. L’API utilise le même issuer et
le même identifiant client. En développement, Vite transmet `/api` à
`http://127.0.0.1:8080` par défaut. `COURSE_AI_DEV_API_URL` change la cible du
proxy et `VITE_API_BASE_URL` sélectionne une origine d’API distincte.

Pour un callback `https://localhost:5173/callback`, configurer également
`https://localhost:5173/logout`. Vite lit le certificat de `localhost` et
sa clé PEM dans `.local/cognito/localhost.pem` et
`.local/cognito/localhost-key.pem` à la racine du dépôt. Le navigateur doit
accepter ce certificat local. Démarrer l’API et ouvrir
`https://localhost:5173/` pour se connecter à l’application.
Le callback et la déconnexion doivent servir la SPA au même niveau que la
page d’accueil.

## Développer un composant

1. Utiliser les dossiers `model/`, `api/`, `hooks/` et `components/`
   de la fonctionnalité dans `src/features/<nom>/`. Colocaliser les tests
   avec leur code.
2. Monter le composant dans `src/playgrounds/` avec les données
   nécessaires pour exercer ses états et ses interactions.
3. Valider l’affichage et les interactions au clavier, sur mobile, tablette et
   desktop. Tester les états utiles au composant, par exemple l’envoi et l’échec
   pour le chat, la correction pour le quiz et le contenu partiel pour la formation.

[Architecture](docs/architecture.md) · [Audit des composants shadcn/ui](docs/ui-audit.md)

## Stack et vérification

React 19, TypeScript strict, Vite, Tailwind CSS 4, shadcn/ui et Geist forment le
socle. La session s’appuie sur `react-oidc-context` et `oidc-client-ts`.
TanStack Query, TanStack Router et Zod servent à composer les fonctionnalités.

```powershell
npm run typecheck
npm run lint
npm run format:check
npm test
npm run build
npx playwright install chromium
npm run test:e2e
```

`npm run api:generate` et `npm run api:check` lisent le
[contrat OpenAPI de l’API Spring](../backend/api/src/main/resources/static/openapi.json).
