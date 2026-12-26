locals {
  assume_by_tasks = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Action    = "sts:AssumeRole"
      Principal = { Service = "ecs-tasks.amazonaws.com" }
    }]
  })

  # Secrets ECS injects into each task at startup.
  injected_secrets = {
    api       = [var.database.api_password_secret_arn]
    worker    = [aws_secretsmanager_secret.openai.arn]
    migration = [var.database.admin_secret_arn, var.database.api_password_secret_arn]
  }

  # SQS calls made by the code of each service.
  queue_statements = {
    api = [
      { actions = ["sqs:SendMessage"], queue = var.queues.commands.arn },
      { actions = ["sqs:ReceiveMessage", "sqs:DeleteMessage"], queue = var.queues.results.arn },
    ]
    worker = [
      { actions = ["sqs:ReceiveMessage", "sqs:DeleteMessage", "sqs:ChangeMessageVisibility"], queue = var.queues.commands.arn },
      { actions = ["sqs:SendMessage"], queue = var.queues.results.arn },
    ]
  }

  telemetry_statements = !var.telemetry_enabled ? [] : [
    {
      Effect   = "Allow"
      Action   = ["logs:PutLogEvents"]
      Resource = "${aws_cloudwatch_log_group.application.arn}:*"
    },
    {
      # These actions do not support resource-level permissions.
      Effect   = "Allow"
      Action   = ["cloudwatch:PutMetricData", "xray:PutTraceSegments", "xray:PutSpans", "xray:PutSpansForIndexing"]
      Resource = "*"
    },
  ]
}

# Execution roles: what ECS needs to start each task.
resource "aws_iam_role" "execution" {
  for_each = local.injected_secrets

  name               = "${var.name}-${each.key}-execution"
  assume_role_policy = local.assume_by_tasks
}

resource "aws_iam_role_policy" "execution" {
  for_each = local.injected_secrets

  name = "start-task"
  role = aws_iam_role.execution[each.key].id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = "ecr:GetAuthorizationToken"
        Resource = "*"
      },
      {
        Effect   = "Allow"
        Action   = ["ecr:BatchCheckLayerAvailability", "ecr:BatchGetImage", "ecr:GetDownloadUrlForLayer"]
        Resource = var.repository_arns
      },
      {
        Effect   = "Allow"
        Action   = ["logs:CreateLogStream", "logs:PutLogEvents"]
        Resource = "${aws_cloudwatch_log_group.service.arn}:*"
      },
      {
        Effect   = "Allow"
        Action   = "secretsmanager:GetSecretValue"
        Resource = each.value
      },
    ]
  })
}

# Task roles: what the running code may call.
resource "aws_iam_role" "task" {
  for_each = local.queue_statements

  name               = "${var.name}-${each.key}-task"
  assume_role_policy = local.assume_by_tasks
}

resource "aws_iam_role_policy" "task" {
  for_each = local.queue_statements

  name = "runtime"
  role = aws_iam_role.task[each.key].id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = concat(
      [for statement in each.value : {
        Effect   = "Allow"
        Action   = statement.actions
        Resource = statement.queue
      }],
      local.telemetry_statements,
    )
  })
}
