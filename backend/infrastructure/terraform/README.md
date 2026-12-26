# Infrastructure AWS de Course AI

Terraform décrit la cible du plan de refactorisation cloud-native : ECS Fargate
pour l’API et le worker, RDS PostgreSQL, SQS, Cognito, S3 et CloudFront pour la
SPA, ALB, Secrets Manager, CloudWatch, ACM et Route 53.

```text
Navigateur ── CloudFront ── S3 privé (SPA)
     ├─────── Cognito (connexion)
     └─────── ALB HTTPS ── API ── RDS PostgreSQL
                            │ ▲
                  commandes ▼ │ résultats
                            SQS ── worker ── OpenAI
```

| Dossier | Contenu |
| --- | --- |
| `account/` | Une fois par compte : bucket d’état, dépôts ECR, connexion GitHub Actions, Transaction Search, budget. |
| `.` | Un environnement complet, `dev` ou `prod`, assemblé dans `main.tf`. |
| `modules/network` | VPC sur deux zones : sous-réseaux publics (ALB, NAT), privés (tâches) et de base de données (sans sortie). |
| `modules/messaging` | Files de commandes et de résultats, avec leurs DLQ. |
| `modules/database` | RDS, certificat racine RDS et mot de passe du rôle SQL de l’API. |
| `modules/identity` | User Pool, client public PKCE et page de connexion. |
| `modules/application` | ALB, cluster, services, tâche de migration, collecteur OpenTelemetry et rôles IAM. |
| `modules/distribution` | Bucket de la SPA, CloudFront, certificat et DNS. |
| `modules/monitoring` | Alarmes, topic SNS et tableau de bord. |
| `modules/delivery` | Rôle que GitHub Actions utilise pour publier. |
| `environments/` | Exemples de variables et de configuration d’état. |

## Prérequis

- Terraform 1.11 ou plus récent, AWS CLI connecté au compte visé, Docker.
- Une zone publique Route 53 pour le domaine. Les certificats s’y valident.
- Une clé API OpenAI.

Les fichiers `*.tfvars`, `*.tfbackend` et l’état sont ignorés par Git. Remplacer
les valeurs d’exemple, dont l’identifiant de compte : Terraform refuse de
travailler sur un autre compte.

## 1. Préparer le compte

```powershell
Set-Location backend/infrastructure/terraform/account
Copy-Item terraform.tfvars.example terraform.tfvars   # à remplir
terraform init
terraform apply
Copy-Item backend.tf.example backend.tf               # à remplir
terraform init -migrate-state
```

La dernière commande déplace l’état local dans le bucket créé. Transaction
Search s’applique à toutes les traces du compte dans la région. Si le compte
possède déjà un fournisseur OIDC GitHub, l’importer avant `apply`.

## 2. Créer l’environnement

```powershell
Set-Location ..
Copy-Item environments/dev.tfvars.example environments/dev.tfvars                 # à remplir
Copy-Item environments/dev.s3.tfbackend.example environments/dev.s3.tfbackend     # à remplir
terraform init -reconfigure -backend-config="environments/dev.s3.tfbackend"
terraform apply -var-file="environments/dev.tfvars"
```

Refaire `init -reconfigure` avec l’autre fichier avant de changer
d’environnement. Sans digest d’image, ce premier passage crée tout sauf les
services et la tâche de migration.

Déposer ensuite la clé OpenAI, que Terraform ne connaît jamais :

```powershell
aws secretsmanager put-secret-value --secret-id (terraform output -raw openai_secret_name) --secret-string "<clé>"
```

## 3. Livrer une version

1. **Publier les images** avec un tag par commit, puis relever leur digest
   (`docker push` l’affiche). Le POM suffit à construire celle de l’API.

   ```powershell
   $tag = git rev-parse --short HEAD
   $registry = "<compte>.dkr.ecr.<région>.amazonaws.com"
   aws ecr get-login-password --region <région> | docker login --username AWS --password-stdin $registry

   docker build --platform linux/amd64 -t "$registry/course-ai/worker:$tag" ../../workers
   docker push "$registry/course-ai/worker:$tag"

   Push-Location ../../api
   .\mvnw.cmd -DskipTests spring-boot:build-image "-Dspring-boot.build-image.imageName=$registry/course-ai/api:$tag"
   Pop-Location
   docker push "$registry/course-ai/api:$tag"
   ```

2. **Migrer la base.** Renseigner `migration_image_digest`, lancer
   `terraform apply`, puis la tâche :

   ```powershell
   $m = terraform output -json migration | ConvertFrom-Json
   $network = "awsvpcConfiguration={subnets=[$($m.subnets -join ',')],securityGroups=[$($m.security_group)]}"
   $task = aws ecs run-task --cluster $m.cluster --task-definition $m.task_definition --launch-type FARGATE `
     --network-configuration $network --query 'tasks[0].taskArn' --output text
   aws ecs wait tasks-stopped --cluster $m.cluster --tasks $task
   aws ecs describe-tasks --cluster $m.cluster --tasks $task --query 'tasks[0].containers[0].exitCode'
   ```

   Continuer si le code vaut `0`. Sinon, lire les flux `migration/` du groupe de
   logs indiqué par `$m.log_group`.

3. **Déployer.** Renseigner `api_image_digest` et `worker_image_digest`, puis
   `terraform apply`. Terraform attend que les services soient stables. ECS
   revient à la version précédente si les nouvelles tâches échouent.

4. **Publier la SPA** avec les valeurs de `terraform output frontend_environment`
   dans `frontend/.env.production.local` :

   ```powershell
   $bucket = terraform output -raw spa_bucket
   $distribution = terraform output -raw distribution_id
   Push-Location ../../../frontend
   npm ci
   npm run build
   aws s3 cp dist/assets "s3://$bucket/assets" --recursive --cache-control "public,max-age=31536000,immutable"
   aws s3 cp dist "s3://$bucket" --recursive --exclude "assets/*" --cache-control "no-cache"
   aws cloudfront create-invalidation --distribution-id $distribution --paths "/index.html"
   Pop-Location
   ```

Avec `self_signup_enabled = false`, créer les comptes dans la console Cognito ou
avec `aws cognito-idp admin-create-user`.

Pour revenir en arrière, remettre les digests précédents et relancer
`terraform apply`. Le schéma doit rester compatible avec l’ancienne version.

## Choix à connaître

- **Migrations.** La tâche utilise l’image de l’API avec Flyway activé et
  `spring.context.exit=onRefresh` : Spring s’arrête une fois les migrations
  passées, sans ouvrir de port. Les services n’exécutent jamais Flyway.
- **Rôles SQL.** `course_ai_admin` possède le schéma et ne sert qu’aux
  migrations. RDS renouvelle son mot de passe. La tâche de migration crée
  `course_ai_api`, qui lit et écrit les lignes sans pouvoir modifier le schéma.
  Pour changer son mot de passe : augmenter `api_db_password_version`, appliquer,
  relancer la migration, puis forcer un déploiement de l’API.
- **TLS vers RDS.** Le pilote vérifie le certificat et le nom du serveur avec le
  certificat racine de la région, fourni à la tâche par `DB_CA_CERTIFICATE`.
- **Worker.** Il n’a accès ni à la base ni à ses secrets. Garder au moins une
  tâche. `GENERATION_MAX_IN_FLIGHT` suit le nombre de tâches multiplié par leur
  concurrence.
- **Télémétrie.** Un collecteur ADOT par tâche envoie logs, métriques et traces à
  CloudWatch. La console ne garde que les avertissements de l’API et les
  diagnostics de démarrage. Un collecteur en panne n’arrête pas le service.
- **GitHub Actions.** Le rôle de livraison publie les images et la SPA et lance
  les migrations depuis l’environnement GitHub du même nom. Il ne peut pas
  modifier l’infrastructure. Aucun workflow ne l’utilise encore.

`prod` active la protection contre la suppression de la base, du User Pool et de
l’ALB, et conserve un dernier snapshot. Restent à traiter avant l’ouverture :
mise à l’échelle automatique du worker, journaux d’accès, WAF, exercice de
restauration et tailles définitives, à fixer d’après des mesures.

## Vérifier

```powershell
terraform fmt -check -recursive
terraform init -backend=false
terraform validate
terraform test
```

Les tests planifient les deux environnements avec un fournisseur AWS simulé. Ils
ne demandent aucun compte et ne créent rien.
