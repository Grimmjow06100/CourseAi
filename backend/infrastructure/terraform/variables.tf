variable "aws_account_id" {
  description = "Account this environment belongs to. Terraform refuses to run against any other."
  type        = string

  validation {
    condition     = can(regex("^[0-9]{12}$", var.aws_account_id))
    error_message = "aws_account_id must contain 12 digits."
  }
}

variable "region" {
  description = "AWS region of the environment."
  type        = string
}

variable "environment" {
  description = "Environment name. prod turns on the protections of the persistent resources."
  type        = string

  validation {
    condition     = contains(["dev", "prod"], var.environment)
    error_message = "environment must be dev or prod."
  }
}

# Domains

variable "route53_zone_name" {
  description = "Existing public Route 53 zone that holds app_domain and api_domain."
  type        = string
}

variable "app_domain" {
  description = "Host name of the SPA, served by CloudFront."
  type        = string
}

variable "api_domain" {
  description = "Host name of the API, served by the load balancer."
  type        = string
}

# Releases

variable "migration_image_digest" {
  description = "Digest (sha256:...) of the API image whose Flyway migrations run next. Set it one apply before api_image_digest."
  type        = string
  default     = null

  validation {
    condition     = var.migration_image_digest == null || can(regex("^sha256:[0-9a-f]{64}$", var.migration_image_digest))
    error_message = "migration_image_digest must look like sha256:<64 hexadecimal characters>."
  }
}

variable "api_image_digest" {
  description = "Digest (sha256:...) of the API image in service. The API service is not created while it is null."
  type        = string
  default     = null

  validation {
    condition     = var.api_image_digest == null || can(regex("^sha256:[0-9a-f]{64}$", var.api_image_digest))
    error_message = "api_image_digest must look like sha256:<64 hexadecimal characters>."
  }
}

variable "worker_image_digest" {
  description = "Digest (sha256:...) of the worker image in service. The worker service is not created while it is null."
  type        = string
  default     = null

  validation {
    condition     = var.worker_image_digest == null || can(regex("^sha256:[0-9a-f]{64}$", var.worker_image_digest))
    error_message = "worker_image_digest must look like sha256:<64 hexadecimal characters>."
  }
}

variable "cpu_architecture" {
  description = "Architecture the images are built for: X86_64 or ARM64."
  type        = string
  default     = "X86_64"

  validation {
    condition     = contains(["X86_64", "ARM64"], var.cpu_architecture)
    error_message = "cpu_architecture must be X86_64 or ARM64."
  }
}

# Capacity

variable "nat_gateway_per_az" {
  description = "One NAT gateway per availability zone instead of a single shared one."
  type        = bool
  default     = false
}

variable "api_desired_count" {
  description = "Number of API tasks."
  type        = number
  default     = 1
}

variable "worker_desired_count" {
  description = "Number of worker tasks."
  type        = number
  default     = 1
}

variable "worker_concurrency" {
  description = "Commands one worker task computes at once. Bounded by the OpenAI quota."
  type        = number
  default     = 4
}

variable "openai_model" {
  description = "OpenAI model used by the worker."
  type        = string
}

variable "db_instance_class" {
  description = "RDS instance class."
  type        = string
  default     = "db.t4g.micro"
}

variable "db_multi_az" {
  description = "Keep a standby database in a second availability zone."
  type        = bool
  default     = false
}

variable "db_backup_retention_days" {
  description = "Days of automated backups, which also bounds point-in-time recovery."
  type        = number
  default     = 7
}

variable "api_db_password_version" {
  description = "Increase to generate a new password for the API's database role. Then run the migration task and redeploy the API."
  type        = number
  default     = 1
}

# Identity

variable "cognito_domain_prefix" {
  description = "Prefix of the Cognito login domain, unique in the region across all AWS accounts."
  type        = string
}

variable "self_signup_enabled" {
  description = "Let visitors create their own account. Otherwise an administrator creates the accounts."
  type        = bool
  default     = false
}

variable "extra_app_origins" {
  description = "Other SPA origins allowed by Cognito and by the API's CORS policy, such as https://localhost:5173 in dev."
  type        = list(string)
  default     = []
}

# Operations

variable "telemetry_enabled" {
  description = "Run an OpenTelemetry collector beside each service and export logs, metrics and traces to CloudWatch."
  type        = bool
  default     = true
}

variable "trace_sample_ratio" {
  description = "Share of traces kept, between 0 and 1."
  type        = number
  default     = 0.1
}

variable "log_retention_days" {
  description = "Retention of the CloudWatch log groups."
  type        = number
  default     = 30
}

variable "alarm_email" {
  description = "Address that receives the alarms. AWS sends it a confirmation link."
  type        = string
  default     = null
}

variable "github_repository" {
  description = "Repository (owner/name) whose GitHub Actions jobs may assume the delivery role, from the GitHub environment named like var.environment."
  type        = string
  default     = "Grimmjow06100/CourseAi"
}
