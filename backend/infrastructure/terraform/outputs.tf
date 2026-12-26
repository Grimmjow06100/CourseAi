output "app_url" {
  value = "https://${var.app_domain}"
}

output "api_url" {
  value = "https://${var.api_domain}"
}

output "frontend_environment" {
  description = "Public values to pass to the production build of the SPA."
  value = {
    VITE_COGNITO_ISSUER       = module.identity.issuer
    VITE_COGNITO_CLIENT_ID    = module.identity.client_id
    VITE_COGNITO_LOGIN_URL    = module.identity.login_url
    VITE_COGNITO_REDIRECT_URI = "https://${var.app_domain}/callback"
    VITE_COGNITO_LOGOUT_URI   = "https://${var.app_domain}/logout"
    VITE_API_BASE_URL         = "https://${var.api_domain}"
  }
}

output "spa_bucket" {
  value = module.distribution.bucket_name
}

output "distribution_id" {
  value = module.distribution.distribution_id
}

output "openai_secret_name" {
  description = "Secret to fill with the OpenAI API key before the worker starts."
  value       = module.application.openai_secret_name
}

output "migration" {
  description = "Arguments of aws ecs run-task for the Flyway migrations."
  value = {
    cluster         = module.application.cluster_name
    task_definition = module.application.migration_family
    subnets         = module.network.private_subnet_ids
    security_group  = module.application.api_security_group_id
    log_group       = module.application.service_log_group
  }
}

output "queue_urls" {
  value = { for name, queue in module.messaging.queues : name => queue.url }
}

output "delivery_role_arn" {
  description = "Role GitHub Actions assumes to publish images and the SPA and to run the migrations."
  value       = module.delivery.role_arn
}
