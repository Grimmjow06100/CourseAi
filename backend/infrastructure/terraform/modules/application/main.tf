locals {
  api_port = 8080
  otlp_url = "http://127.0.0.1:4318"

  # SQL the migration task runs before Flyway: it creates the API's role and lets it read and
  # write the tables. Flyway joins these statements into one script, hence the semicolons.
  # Spring replaces API_DB_PASSWORD with the injected secret.
  api_role_sql = [
    "DO $$ BEGIN IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '${var.database.api_username}') THEN CREATE ROLE ${var.database.api_username} LOGIN; END IF; END $$;",
    "ALTER ROLE ${var.database.api_username} PASSWORD '$${API_DB_PASSWORD}';",
    "GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ${var.database.api_username};",
    "GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ${var.database.api_username};",
    "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ${var.database.api_username};",
    "ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO ${var.database.api_username};",
  ]

  # Settings the API needs to start, whether it serves requests or runs the migrations.
  api_base_environment = {
    SPRING_PROFILES_ACTIVE = "prod"
    DB_URL                 = var.database.jdbc_url
    DB_CA_CERTIFICATE      = var.database.ca_certificate
    COGNITO_ISSUER         = var.cognito_issuer
    COGNITO_CLIENT_ID      = var.cognito_client
    CORS_ALLOWED_ORIGINS   = join(",", var.app_origins)
  }

  migration_environment = merge(
    local.api_base_environment,
    {
      DB_USERNAME                  = var.database.admin_username
      SPRING_FLYWAY_ENABLED        = "true"
      GENERATION_RETENTION_ENABLED = "false"
      TELEMETRY_ENABLED            = "false"
      # Spring exits once the context is ready, before it opens the HTTP port. The exit code is 0
      # when every migration succeeded and 1 otherwise.
      JAVA_TOOL_OPTIONS = "-Dspring.context.exit=onRefresh"
    },
    { for index, sql in local.api_role_sql : "SPRING_FLYWAY_INITSQLS_${index}" => sql },
  )

  api_environment = merge(
    local.api_base_environment,
    {
      DB_USERNAME = var.database.api_username
      SERVER_PORT = tostring(local.api_port)
      # Longer than the load balancer's idle timeout, which must be the first to close a connection.
      HTTP_IDLE_TIMEOUT     = "75s"
      SQS_REGION            = var.region
      SQS_COMMAND_QUEUE_URL = var.queues.commands.url
      SQS_RESULT_QUEUE_URL  = var.queues.results.url
      # Commands beyond what the workers compute at once wait in PostgreSQL, where they cannot expire.
      GENERATION_MAX_IN_FLIGHT = tostring(max(1, var.worker_desired_count * var.worker_concurrency))
      TELEMETRY_ENABLED        = tostring(var.telemetry_enabled)
    },
    !var.telemetry_enabled ? {} : {
      OTEL_TRACES_SAMPLER_ARG                                                 = tostring(var.trace_sample_ratio)
      MANAGEMENT_OPENTELEMETRY_OTLP_ENDPOINT                                  = local.otlp_url
      MANAGEMENT_OPENTELEMETRY_RESOURCEATTRIBUTES_DEPLOYMENT_ENVIRONMENT_NAME = var.environment
      MANAGEMENT_LOGGING_EXPORT_OTLP_ENABLED                                  = "true"
      MANAGEMENT_OTLP_METRICS_EXPORT_URL                                      = "${local.otlp_url}/v1/metrics"
      # The collector already exports every log. The console keeps warnings and startup failures.
      LOGGING_THRESHOLD_CONSOLE = "WARN"
    },
  )

  worker_environment = merge(
    {
      APP_ENV                       = var.environment
      APP_VERSION                   = coalesce(var.worker_image_digest, "none")
      OPENAI_MODEL                  = var.openai_model
      GENERATION_SQS_REGION         = var.region
      GENERATION_SQS_QUEUE_URL      = var.queues.commands.url
      SQS_RESULT_QUEUE_URL          = var.queues.results.url
      GENERATION_WORKER_CONCURRENCY = tostring(var.worker_concurrency)
      TELEMETRY_ENABLED             = tostring(var.telemetry_enabled)
    },
    !var.telemetry_enabled ? {} : {
      OTEL_EXPORTER_OTLP_ENDPOINT = local.otlp_url
      OTEL_LOGS_EXPORTER          = "otlp"
      OTEL_TRACES_SAMPLER_ARG     = tostring(var.trace_sample_ratio)
    },
  )

  # Collector that runs beside each service. It is not essential: the service goes on without it.
  collectors = {
    for service in ["api", "worker"] : service => !var.telemetry_enabled ? [] : [{
      name              = "collector"
      image             = "public.ecr.aws/aws-observability/aws-otel-collector:v0.52.0"
      essential         = false
      memory            = 256
      memoryReservation = 128
      environment = [{
        name = "AOT_CONFIG_CONTENT"
        value = templatefile("${path.module}/collector.yaml.tftpl", {
          region     = var.region
          log_group  = aws_cloudwatch_log_group.application.name
          log_stream = service
        })
      }]
      healthCheck = {
        command     = ["CMD", "/healthcheck"]
        interval    = 30
        timeout     = 5
        retries     = 3
        startPeriod = 10
      }
      logConfiguration = local.log_configuration["${service}-collector"]
    }]
  }

  # Started first and therefore stopped last, so that it receives the final signals of the service.
  depends_on_collector = !var.telemetry_enabled ? [] : [{ containerName = "collector", condition = "START" }]

  log_configuration = {
    for prefix in ["api", "api-collector", "worker", "worker-collector", "migration"] : prefix => {
      logDriver = "awslogs"
      options = {
        awslogs-group         = aws_cloudwatch_log_group.service.name
        awslogs-region        = var.region
        awslogs-stream-prefix = prefix
      }
    }
  }
}

resource "aws_ecs_cluster" "main" {
  name = var.name

  setting {
    name  = "containerInsights"
    value = "enabled"
  }
}

# Console output of the containers: startup failures, warnings and collector diagnostics.
resource "aws_cloudwatch_log_group" "service" {
  name              = "/course-ai/${var.environment}/console"
  retention_in_days = var.log_retention_days
}

# Application logs received through OpenTelemetry.
resource "aws_cloudwatch_log_group" "application" {
  name              = "/course-ai/${var.environment}/application"
  retention_in_days = var.log_retention_days
}

resource "aws_cloudwatch_log_stream" "application" {
  for_each = toset(["api", "worker"])

  name           = each.key
  log_group_name = aws_cloudwatch_log_group.application.name
}

# Terraform creates the secret, an operator fills it: the key never reaches the code or the state.
resource "aws_secretsmanager_secret" "openai" {
  name                    = "${var.name}/openai-api-key"
  description             = "OpenAI API key of the worker"
  recovery_window_in_days = var.protected ? 30 : 0
}

# Flyway migrations, started by hand or by the pipeline with aws ecs run-task.
resource "aws_ecs_task_definition" "migration" {
  count = var.migration_image_digest == null ? 0 : 1

  family                   = "${var.name}-migration"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 512
  memory                   = 2048
  execution_role_arn       = aws_iam_role.execution["migration"].arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = var.cpu_architecture
  }

  container_definitions = jsonencode([{
    name        = "migration"
    image       = "${var.api_repository_url}@${var.migration_image_digest}"
    essential   = true
    environment = [for name, value in local.migration_environment : { name = name, value = value }]
    secrets = [
      { name = "DB_PASSWORD", valueFrom = "${var.database.admin_secret_arn}:password::" },
      { name = "API_DB_PASSWORD", valueFrom = var.database.api_password_secret_arn },
    ]
    logConfiguration = local.log_configuration["migration"]
  }])
}

resource "aws_ecs_task_definition" "api" {
  count = var.api_image_digest == null ? 0 : 1

  family                   = "${var.name}-api"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 512
  memory                   = 2048
  execution_role_arn       = aws_iam_role.execution["api"].arn
  task_role_arn            = aws_iam_role.task["api"].arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = var.cpu_architecture
  }

  container_definitions = jsonencode(concat([{
    name         = "api"
    image        = "${var.api_repository_url}@${var.api_image_digest}"
    essential    = true
    portMappings = [{ containerPort = local.api_port, protocol = "tcp" }]
    environment  = [for name, value in local.api_environment : { name = name, value = value }]
    secrets      = [{ name = "DB_PASSWORD", valueFrom = var.database.api_password_secret_arn }]
    dependsOn    = local.depends_on_collector
    # Spring drains HTTP requests for 30 seconds, then waits up to 35 seconds for the SQS polls.
    stopTimeout      = 75
    logConfiguration = local.log_configuration["api"]
  }], local.collectors["api"]))
}

resource "aws_ecs_service" "api" {
  count = var.api_image_digest == null ? 0 : 1

  name                              = "api"
  cluster                           = aws_ecs_cluster.main.id
  task_definition                   = aws_ecs_task_definition.api[0].arn
  desired_count                     = var.api_desired_count
  launch_type                       = "FARGATE"
  health_check_grace_period_seconds = 120
  propagate_tags                    = "SERVICE"
  wait_for_steady_state             = true

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  network_configuration {
    subnets         = var.private_subnet_ids
    security_groups = [aws_security_group.api.id]
  }

  load_balancer {
    target_group_arn = aws_lb_target_group.api.arn
    container_name   = "api"
    container_port   = local.api_port
  }

  depends_on = [
    aws_lb_listener.https,
    aws_iam_role_policy.execution,
    aws_iam_role_policy.task,
    aws_vpc_security_group_egress_rule.api_to_database,
    aws_vpc_security_group_egress_rule.https,
    aws_vpc_security_group_ingress_rule.database_from_api,
  ]
}

resource "aws_ecs_task_definition" "worker" {
  count = var.worker_image_digest == null ? 0 : 1

  family                   = "${var.name}-worker"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = 256
  memory                   = 512
  execution_role_arn       = aws_iam_role.execution["worker"].arn
  task_role_arn            = aws_iam_role.task["worker"].arn

  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = var.cpu_architecture
  }

  container_definitions = jsonencode(concat([{
    name        = "worker"
    image       = "${var.worker_repository_url}@${var.worker_image_digest}"
    essential   = true
    environment = [for name, value in local.worker_environment : { name = name, value = value }]
    secrets     = [{ name = "OPENAI_API_KEY", valueFrom = aws_secretsmanager_secret.openai.arn }]
    dependsOn   = local.depends_on_collector
    # SQS delivers an interrupted command again: there is no need to wait for the computation.
    stopTimeout = 30
    healthCheck = {
      command     = ["CMD", "wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8081/health/live"]
      interval    = 30
      timeout     = 5
      retries     = 3
      startPeriod = 10
    }
    logConfiguration = local.log_configuration["worker"]
  }], local.collectors["worker"]))
}

resource "aws_ecs_service" "worker" {
  count = var.worker_image_digest == null ? 0 : 1

  name                  = "worker"
  cluster               = aws_ecs_cluster.main.id
  task_definition       = aws_ecs_task_definition.worker[0].arn
  desired_count         = var.worker_desired_count
  launch_type           = "FARGATE"
  propagate_tags        = "SERVICE"
  wait_for_steady_state = true

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  network_configuration {
    subnets         = var.private_subnet_ids
    security_groups = [aws_security_group.worker.id]
  }

  depends_on = [
    aws_iam_role_policy.execution,
    aws_iam_role_policy.task,
    aws_vpc_security_group_egress_rule.https,
  ]
}
