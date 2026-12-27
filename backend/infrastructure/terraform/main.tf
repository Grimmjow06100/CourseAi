locals {
  name       = "course-ai-${var.environment}"
  production = var.environment == "prod"

  tags = {
    Project     = "course-ai"
    Environment = var.environment
    ManagedBy   = "terraform"
  }

  app_origins = concat(["https://${var.app_domain}"], var.extra_app_origins)
}

data "aws_route53_zone" "main" {
  name = var.route53_zone_name
}

# Created once per account by the account/ configuration.
data "aws_ecr_repository" "api" {
  name = "course-ai/api"
}

data "aws_ecr_repository" "worker" {
  name = "course-ai/worker"
}

module "network" {
  source = "./modules/network"

  name               = local.name
  region             = var.region
  nat_gateway_per_az = var.nat_gateway_per_az
}

module "messaging" {
  source = "./modules/messaging"

  name = local.name
}

module "database" {
  source = "./modules/database"

  name                    = local.name
  region                  = var.region
  vpc_id                  = module.network.vpc_id
  subnet_ids              = module.network.database_subnet_ids
  instance_class          = var.db_instance_class
  multi_az                = var.db_multi_az
  backup_retention_days   = var.db_backup_retention_days
  protected               = local.production
  api_db_password_version = var.api_db_password_version
}

module "identity" {
  source = "./modules/identity"

  name                = local.name
  domain_prefix       = var.cognito_domain_prefix
  app_origins         = local.app_origins
  self_signup_enabled = var.self_signup_enabled
  protected           = local.production
}

module "distribution" {
  source = "./modules/distribution"

  providers = {
    aws           = aws
    aws.us_east_1 = aws.us_east_1
  }

  name       = local.name
  account_id = var.aws_account_id
  domain     = var.app_domain
  zone_id    = data.aws_route53_zone.main.zone_id
  protected  = local.production

  # The browser reads the OIDC metadata and keys from the issuer, and exchanges
  # its code for tokens on the login domain.
  connect_origins = [
    "https://${var.api_domain}",
    regex("^https://[^/]+", module.identity.issuer),
    module.identity.login_url,
  ]
}

module "application" {
  source = "./modules/application"

  name             = local.name
  environment      = var.environment
  region           = var.region
  domain           = var.api_domain
  zone_id          = data.aws_route53_zone.main.zone_id
  cpu_architecture = var.cpu_architecture

  vpc_id             = module.network.vpc_id
  public_subnet_ids  = module.network.public_subnet_ids
  private_subnet_ids = module.network.private_subnet_ids

  api_repository_url     = data.aws_ecr_repository.api.repository_url
  worker_repository_url  = data.aws_ecr_repository.worker.repository_url
  repository_arns        = [data.aws_ecr_repository.api.arn, data.aws_ecr_repository.worker.arn]
  migration_image_digest = var.migration_image_digest
  api_image_digest       = var.api_image_digest
  worker_image_digest    = var.worker_image_digest

  api_desired_count    = var.api_desired_count
  worker_desired_count = var.worker_desired_count
  worker_concurrency   = var.worker_concurrency
  openai_model         = var.openai_model

  database       = module.database.connection
  queues         = module.messaging.queues
  cognito_issuer = module.identity.issuer
  cognito_client = module.identity.client_id
  app_origins    = local.app_origins

  telemetry_enabled  = var.telemetry_enabled
  trace_sample_ratio = var.trace_sample_ratio
  log_retention_days = var.log_retention_days
  protected          = local.production
}

module "monitoring" {
  source = "./modules/monitoring"

  name                    = local.name
  region                  = var.region
  alarm_email             = var.alarm_email
  queue_names             = module.messaging.queue_names
  dead_letter_queue_names = module.messaging.dead_letter_queue_names
  db_instance_id          = module.database.instance_id
  load_balancer_suffix    = module.application.load_balancer_suffix
  target_group_suffix     = module.application.target_group_suffix
  cluster_name            = module.application.cluster_name
  api_running             = var.api_image_digest != null
}

module "delivery" {
  source = "./modules/delivery"

  name                     = local.name
  environment              = var.environment
  account_id               = var.aws_account_id
  region                   = var.region
  github_repository        = var.github_repository
  repository_arns          = [data.aws_ecr_repository.api.arn, data.aws_ecr_repository.worker.arn]
  spa_bucket_arn           = module.distribution.bucket_arn
  distribution_arn         = module.distribution.distribution_arn
  cluster_arn              = module.application.cluster_arn
  migration_family         = module.application.migration_family
  migration_execution_role = module.application.migration_execution_role_arn
}
