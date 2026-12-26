# Checks what each container receives and may do.

# The provider validates the shape of these ARNs.
mock_provider "aws" {
  mock_resource "aws_lb" {
    defaults = { arn = "arn:aws:elasticloadbalancing:eu-north-1:123456789012:loadbalancer/app/test/1" }
  }
  mock_resource "aws_lb_target_group" {
    defaults = { arn = "arn:aws:elasticloadbalancing:eu-north-1:123456789012:targetgroup/test/1" }
  }
  mock_resource "aws_iam_role" {
    defaults = { arn = "arn:aws:iam::123456789012:role/test" }
  }
  mock_resource "aws_ecs_cluster" {
    defaults = { arn = "arn:aws:ecs:eu-north-1:123456789012:cluster/test" }
  }
  mock_resource "aws_ecs_task_definition" {
    defaults = { arn = "arn:aws:ecs:eu-north-1:123456789012:task-definition/test:1" }
  }
  mock_resource "aws_secretsmanager_secret" {
    defaults = { arn = "arn:aws:secretsmanager:eu-north-1:123456789012:secret:test" }
  }
  mock_resource "aws_cloudwatch_log_group" {
    defaults = { arn = "arn:aws:logs:eu-north-1:123456789012:log-group:test" }
  }
  mock_resource "aws_acm_certificate" {
    defaults = {
      arn = "arn:aws:acm:eu-north-1:123456789012:certificate/test"
      domain_validation_options = [{
        domain_name           = "api.dev.example.com"
        resource_record_name  = "_validation.api.dev.example.com"
        resource_record_type  = "CNAME"
        resource_record_value = "_value.acm-validations.aws"
      }]
    }
  }
}

variables {
  name                   = "course-ai-dev"
  environment            = "dev"
  region                 = "eu-north-1"
  domain                 = "api.dev.example.com"
  zone_id                = "Z1"
  cpu_architecture       = "X86_64"
  vpc_id                 = "vpc-1"
  public_subnet_ids      = ["subnet-1", "subnet-2"]
  private_subnet_ids     = ["subnet-3", "subnet-4"]
  api_repository_url     = "123456789012.dkr.ecr.eu-north-1.amazonaws.com/course-ai/api"
  worker_repository_url  = "123456789012.dkr.ecr.eu-north-1.amazonaws.com/course-ai/worker"
  repository_arns        = ["arn:aws:ecr:eu-north-1:123456789012:repository/course-ai/api"]
  migration_image_digest = "sha256:1"
  api_image_digest       = "sha256:1"
  worker_image_digest    = "sha256:2"
  api_desired_count      = 1
  worker_desired_count   = 2
  worker_concurrency     = 4
  openai_model           = "test-model"
  database = {
    jdbc_url                = "jdbc:postgresql://db.internal:5432/course_ai"
    ca_certificate          = "certificate"
    port                    = 5432
    security_group_id       = "sg-db"
    admin_username          = "course_ai_admin"
    admin_secret_arn        = "arn:aws:secretsmanager:eu-north-1:123456789012:secret:admin"
    api_username            = "course_ai_api"
    api_password_secret_arn = "arn:aws:secretsmanager:eu-north-1:123456789012:secret:api"
  }
  queues = {
    commands = { arn = "arn:commands", url = "https://sqs.eu-north-1.amazonaws.com/123456789012/commands" }
    results  = { arn = "arn:results", url = "https://sqs.eu-north-1.amazonaws.com/123456789012/results" }
  }
  cognito_issuer     = "https://cognito-idp.eu-north-1.amazonaws.com/eu-north-1_test"
  cognito_client     = "client"
  app_origins        = ["https://app.dev.example.com"]
  telemetry_enabled  = true
  trace_sample_ratio = 0.1
  log_retention_days = 30
  protected          = false
}

run "containers" {
  command = apply

  module {
    source = "./modules/application"
  }

  assert {
    condition = [for secret in jsondecode(aws_ecs_task_definition.api[0].container_definitions)[0].secrets : secret.valueFrom] == [
      var.database.api_password_secret_arn
    ]
    error_message = "The API must only receive the password of its own database role."
  }

  # Without the URL of the commands queue, the API starts but never sends a job to the worker.
  assert {
    condition = alltrue([
      for name, queue in { SQS_COMMAND_QUEUE_URL = "commands", SQS_RESULT_QUEUE_URL = "results" } : contains(
        jsondecode(aws_ecs_task_definition.api[0].container_definitions)[0].environment,
        { name = name, value = var.queues[queue].url },
      )
    ])
    error_message = "The API must receive the URL of both queues."
  }

  assert {
    condition = [for secret in jsondecode(aws_ecs_task_definition.worker[0].container_definitions)[0].secrets : secret.name] == [
      "OPENAI_API_KEY"
    ]
    error_message = "The worker must only receive the OpenAI key."
  }

  assert {
    condition = !anytrue([
      for variable in jsondecode(aws_ecs_task_definition.worker[0].container_definitions)[0].environment : startswith(variable.name, "DB_")
    ])
    error_message = "The worker does not use the database."
  }

  assert {
    condition = contains(
      jsondecode(aws_ecs_task_definition.api[0].container_definitions)[0].environment,
      { name = "GENERATION_MAX_IN_FLIGHT", value = "8" },
    )
    error_message = "The API must send as many commands as the workers compute at once."
  }

  assert {
    condition = contains(
      jsondecode(aws_ecs_task_definition.migration[0].container_definitions)[0].environment,
      { name = "SPRING_FLYWAY_INITSQLS_1", value = "ALTER ROLE course_ai_api PASSWORD '$${API_DB_PASSWORD}';" },
    )
    error_message = "Spring, not Terraform, must insert the password of the API role."
  }

  assert {
    condition = [for statement in jsondecode(aws_iam_role_policy.task["worker"].policy).Statement : statement.Resource if startswith(try(statement.Action[0], ""), "sqs:")] == [
      "arn:commands", "arn:results"
    ]
    error_message = "The worker reads commands and publishes results."
  }
}

run "telemetry_can_be_disabled" {
  command = apply

  module {
    source = "./modules/application"
  }

  variables {
    telemetry_enabled = false
  }

  assert {
    condition     = length(jsondecode(aws_ecs_task_definition.api[0].container_definitions)) == 1
    error_message = "No collector must run when the telemetry is disabled."
  }
}
