# Audit des composants frontend

Audit du 6 décembre 2026 sur les écrans rendus par l’atelier React et la
connexion Cognito.

## Constats

- Le dépôt disposait de la configuration New York de shadcn/ui, de Tailwind
  CSS 4, de Radix UI et de l’utilitaire `cn`. Les contrôles et les cartes
  étaient définis directement dans l’atelier et ses fonctionnalités.
- Les palettes des écrans d’identité et du chat étaient définies séparément.
  Les bordures, états de survol, champs et boutons avaient des styles
  répétés dans le CSS du chat.
- L’atelier compose les modes mock et API. TanStack Query suit les états
  serveur, OpenAPI type les appels, et Zod valide la demande et les réponses.
  Le paquet d’authentification expose la session vérifiée à cette composition.
  Le parcours de spécification, ses questions conditionnelles et la
  confirmation du brief sont portés par la fonctionnalité de génération.

## Intégration

| Écran ou interaction       | Primitives utilisées                                                                        |
| -------------------------- | ------------------------------------------------------------------------------------------- |
| Atelier et session         | `Button` pour les actions, `Card` pour les panneaux                                         |
| Apparence de l’application | `NativeSelect` pour Système, Clair et Sombre                                                |
| Demande et technologies    | `Textarea`, `Input` et `Label`                                                              |
| Choix du questionnaire     | `RadioGroup` pour un choix et les questions oui/non, `Checkbox` pour les réponses multiples |
| Erreurs et vérification    | `Alert` et `AlertDescription`                                                               |
| Brief et aperçu du cours   | `Card` pour le récapitulatif et les modules                                                 |

Les neuf primitives proviennent du registre officiel New York v4. Elles
utilisent le `cn` du dépôt et s’appuient sur les dépendances présentes.
Les variables de `src/index.css` donnent une palette commune au chat, à la
connexion et au menu d’apparence. La préférence Système résout la palette
claire ou sombre à la racine du document.

Les fonctionnalités composent ces primitives. Les messages portent
l’identité des intervenants, le fil contrôle le défilement, et le
questionnaire contrôle la validation par tour et les dépendances entre
questions.

## Vérification

Avec `NativeSelect`, le JavaScript minifié du build pèse 501,80 ko
(153,05 ko en gzip). Le premier essai avec `Select` pesait 572,31 ko.
Le build Vite signale encore son seuil de 500 ko pour le fichier JavaScript.

Le parcours Playwright couvre le clavier du sélecteur d’apparence, des choix
simples et des cases à cocher, la limite de sélections, le changement de
thème et le retour à l’écran de connexion. Axe contrôle le rendu clair
de l’atelier et le questionnaire en sombre. Les appels Cognito et HTTP du
scénario connecté utilisent des fixtures.

[Registre shadcn/ui](https://ui.shadcn.com/docs/registry) · [Licence des primitives](../public/shadcn-license.txt)
