variable "name" { type = string }
variable "environment" { type = string }
variable "region" { type = string }
variable "domain" { type = string }
variable "zone_id" { type = string }
variable "cpu_architecture" { type = string }

variable "vpc_id" { type = string }
variable "public_subnet_ids" { type = list(string) }
variable "private_subnet_ids" { type = list(string) }

variable "api_repository_url" { type = string }
variable "worker_repository_url" { type = string }
variable "repository_arns" { type = list(string) }
variable "migration_image_digest" { type = string }
variable "api_image_digest" { type = string }
variable "worker_image_digest" { type = string }

variable "api_desired_count" { type = number }
variable "worker_desired_count" { type = number }
variable "worker_concurrency" { type = number }
variable "openai_model" { type = string }

variable "database" {
  type = object({
    jdbc_url                = string
    ca_certificate          = string
    port                    = number
    security_group_id       = string
    admin_username          = string
    admin_secret_arn        = string
    api_username            = string
    api_password_secret_arn = string
  })
}

variable "queues" {
  type = map(object({ arn = string, url = string }))
}

variable "cognito_issuer" { type = string }
variable "cognito_client" { type = string }
variable "app_origins" { type = list(string) }

variable "telemetry_enabled" { type = bool }
variable "trace_sample_ratio" { type = number }
variable "log_retention_days" { type = number }
variable "protected" { type = bool }
