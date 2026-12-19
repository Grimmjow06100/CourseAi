# Baseline pré-migration cloud-native

> Cette baseline conserve la situation Go et les preuves de la période
> étudiée. Les chemins `backend/` de cette capture désignent le module
> désormais déplacé sous `backend-legacy/`. Voir le
> [guide backend actuel](../backend/README.md) pour le portage Spring Boot.

Cette baseline empêche qu'un agent transforme une proposition d'architecture en
décision implicite. Elle décrit l'état observé le 23 novembre 2026, avant toute
implémentation AWS, sur la branche `refactor/aws-cloud-native-migration` à partir
du commit `b4c5df2c98fadd1a125b41f9fb84c100cb892bc0`.

## Niveaux de preuve

- **Vérifié dans le dépôt** : présent dans le code, un contrat, une
  configuration ou un test versionné.
- **Documenté** : décrit par un guide, mais non confirmé sur un environnement
  distant pendant cette baseline.
- **Proposé** : option d'architecture à faire approuver avant implémentation.
- **Inconnu** : information d'environnement ou de produit à obtenir.

## État de départ

| Domaine | État | Preuve ou limite |
|---|---|---|
| Frontend | SPA React/Vite séparée | Vérifié dans `frontend`; Vercel est documenté, pas contrôlé en ligne ici |
| API | Binaire Go/Gin sans dépendance OpenAI | Vérifié dans `cmd/api` et `internal/config` |
| Worker | Binaire Go distinct avec OpenAI et prompts | Vérifié dans `cmd/worker` |
| Image | Une image non-root contient API, worker, Goose, migrations et prompts | Vérifié dans `backend/Dockerfile` |
| Base | PostgreSQL, Goose, pgx et sqlc ; dernière migration `00017` | Vérifié dans `backend/migrations` |
| Queue | Jobs PostgreSQL durables avec lease, heartbeat, retry et fencing | Vérifié dans domain/service/infrastructure |
| Auth | Clerk bearer JWT et ownership par sujet Clerk | Vérifié dans middleware, services et schéma |
| IA | OpenAI Responses API et Structured Outputs | Vérifié dans l'adapter et les schémas |
| Exploitation | Logs JSON, request IDs, probes process/DB | Vérifié ; métriques/traces distantes non constatées |
| Livraison | Railway API/worker et Vercel sont configurés/documentés | État réel des déploiements non vérifié pendant la baseline |
| AWS | Aucun IaC AWS dans le dépôt | Aucune ressource AWS créée ou inspectée pendant l'audit |

PostgreSQL local utilise l'image 16 dans `docker-compose.yml`, tandis que la CI
utilise PostgreSQL 17. La version cible RDS et la répétition des migrations sur
cette version sont donc une décision explicite de phase 0/3, pas une déduction.

## Vérification lors de la capture

La capture locale du 23 novembre 2026 établit un état de départ, mais pas une CI
entièrement verte :

- le rapport contextuel, les liens locaux, sqlc, `go vet`, `staticcheck`, les
  tests Go standards et le race detector ont réussi ;
- les types OpenAPI, TypeScript, le formatage, ESLint et ses gardes
  d'architecture, 100 tests Vitest, le build et 136 scénarios Playwright ont
  réussi ; 8 scénarios étaient exclus par leur viewport ;
- le build conserve l'avertissement connu sur les chunks JavaScript supérieurs
  à 500 ko ;
- `govulncheck` a bloqué sur 11 vulnérabilités atteignables : le poste utilise
  Go `1.27.0` alors que les correctifs demandent au moins `1.27.4`, et le module
  `golang.org/x/net` `v0.57.0` doit atteindre au moins `v0.60.0` selon le scan ;
- le shell local utilise Node 22 alors que le projet déclare Node 24. Les tests
  frontend sont informatifs, mais doivent être rejoués sous Node 24 pour la
  baseline de livraison ;
- la suite d'intégration PostgreSQL n'a pas été menée à son terme pendant cette
  tâche documentaire.

### Suivi du 28 novembre 2026

Sur la copie de travail candidate, `govulncheck` avec Go 1.27.4 a confirmé
cinq vulnérabilités atteignables dans `golang.org/x/net` v0.57.0. Le module
Go et le build Docker utilisent désormais Go 1.27.4. Les dépendances ont
été mises à jour vers `golang.org/x/net` v0.62.0 et
`golang.org/x/crypto` v0.59.0.

Le scan final `GOOS=linux CGO_ENABLED=0 govulncheck -show=verbose ./...`
a analysé 34 modules et la bibliothèque standard sans signaler de
vulnérabilité dans les symboles appelés, les packages importés ou les modules
requis. Les binaires Linux API et worker compilent avec ces versions.

Le contrôle de sécurité Go est validé sur cette copie de travail. La phase 1
reste ouverte jusqu'à l'exécution de la CI complète sur le commit candidat.

## Cible proposée, non approuvée

Le plan de migration propose l'architecture suivante.

- ECS Fargate pour deux services indépendants API et worker ;
- ECR pour l'image, RDS PostgreSQL pour les données et la queue ;
- S3/CloudFront pour la SPA ;
- Cognito User Pool pour remplacer Clerk dans une phase séparée ;
- CloudWatch, Secrets Manager, ACM/Route 53 et un ALB ;
- AWS CDK TypeScript et GitHub Actions avec OIDC.

Les décisions d'architecture proposées restent à valider. Aucun changement de code,
provisionnement, déploiement ou migration de données ne doit être inféré de leur
présence.

## Garde-fous de migration

1. Conserver API et worker séparés, y compris leurs secrets et leur scaling.
2. Ne pas introduire SQS, DynamoDB, Aurora ou EKS sans limite mesurée et nouvelle
   décision. La queue PostgreSQL porte déjà des garanties métier importantes.
3. Ne pas exécuter OpenAI dans une transaction et ne pas relâcher les fences de
   génération pour faciliter un déploiement.
4. Exécuter Goose dans une tâche one-shot contrôlée avant le déploiement
   compatible. Ne pas lancer les migrations dans chaque replica.
5. Répéter sauvegarde, restauration et migrations sur une copie avant toute
   bascule de données.
6. Traiter la migration Clerk vers Cognito comme une migration d'identité et
   d'ownership, pas comme un simple changement de validateur JWT.
7. Drainer ou réconcilier les jobs actifs avant le cutover des workers. Ne pas
   copier aveuglément des claims en cours.
8. Garder Railway/Vercel et la base source disponibles tant que le checkpoint de
   rollback de la phase n'est pas validé.

## Portes avant implémentation

### Phase 0 — décisions requises

- [ ] Région AWS et séparation des comptes/environnements.
- [ ] Budget mensuel, seuils d'alerte et topologie réseau budget ou renforcée.
- [ ] Domaine, DNS et stratégie de certificats.
- [ ] RPO, RTO, disponibilité attendue et choix Single-AZ/Multi-AZ.
- [ ] Inventaire des données de production, volume, jobs actifs et fenêtre de
  bascule.
- [ ] Stratégie des comptes existants Clerk : coexistence, mapping, migration ou
  recréation.
- [ ] Validation explicite des décisions d'architecture proposées.

### Phase 1 — baseline de livraison

- [ ] Rejouer toute la CI sur le commit candidat et conserver les résultats.
- [ ] Construire l'image par digest/commit et tester séparément les deux
  commandes.
- [ ] Générer un SBOM et définir le seuil de vulnérabilités bloquant.
- [ ] Inventorier les noms de configuration par service sans copier les valeurs
  secrètes.
- [ ] Définir tags, rétention d'images, politique de rollback et promotion entre
  environnements.
- [ ] Définir les métriques et alarmes minimales : disponibilité, erreurs API,
  backlog/âge des jobs, retries, saturation DB, coût et quota OpenAI.

### Phases suivantes

- [ ] `cdk synth`/`cdk diff` revus pour un environnement dev isolé.
- [ ] Restauration RDS et migrations Goose répétées sur snapshot/copie.
- [ ] Smoke tests API/worker et génération bornée en staging.
- [ ] E2E réel pour l'identité retenue et vérification d'ownership multi-compte.
- [ ] Runbooks de déploiement, incident, restauration et rollback exercés.
- [ ] Bascule progressive seulement après critères d'acceptation et de retour
  arrière approuvés.

## Inconnues bloquantes

Le dépôt ne permet pas de connaître le trafic, la taille réelle de la base, la
durée et le coût des jobs, les quotas OpenAI, les SLO, les contraintes RGPD, les
ressources Railway/Vercel actives ou la faisabilité produit de migration des
comptes. Un agent doit demander ou mesurer ces données ; il ne doit pas les
inventer.

## Première séquence sûre

1. Faire approuver les décisions de phase 0 et consigner leur validation.
2. Capturer une exécution verte de la baseline CI et corriger toute dérive
   documentaire révélée.
3. Ajouter l'IaC d'un environnement dev sans toucher à la production.
4. Tester RDS, restauration et migrations avant ECS.
5. Déployer API/worker en staging, puis le frontend.
6. Traiter Cognito dans un lot applicatif séparé.

Cette baseline constitue l'état de départ versionné avec le code.
