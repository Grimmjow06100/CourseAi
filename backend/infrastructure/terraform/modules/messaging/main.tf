variable "name" { type = string }

locals {
  # Same settings as scripts/start-sqs-worker.ps1.
  queues = {
    # The worker extends the visibility of a command while it computes.
    commands = { max_receive_count = 5, visibility_seconds = 300 }
    # The API retries a result every minute: 20 receptions ride out a 20-minute database outage.
    results = { max_receive_count = 20, visibility_seconds = 60 }
  }
}

# A message keeps its original age in the dead-letter queue, which therefore retains messages longer.
resource "aws_sqs_queue" "dead_letter" {
  for_each = local.queues

  name                      = "${var.name}-${each.key}-dlq"
  message_retention_seconds = 14 * 24 * 3600
  sqs_managed_sse_enabled   = true
}

resource "aws_sqs_queue" "main" {
  for_each = local.queues

  name                       = "${var.name}-${each.key}"
  message_retention_seconds  = 4 * 24 * 3600
  visibility_timeout_seconds = each.value.visibility_seconds
  receive_wait_time_seconds  = 20
  sqs_managed_sse_enabled    = true

  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.dead_letter[each.key].arn
    maxReceiveCount     = each.value.max_receive_count
  })
}

resource "aws_sqs_queue_redrive_allow_policy" "dead_letter" {
  for_each = local.queues

  queue_url = aws_sqs_queue.dead_letter[each.key].url

  redrive_allow_policy = jsonencode({
    redrivePermission = "byQueue"
    sourceQueueArns   = [aws_sqs_queue.main[each.key].arn]
  })
}

output "queues" {
  description = "ARN and URL of the commands and results queues."
  value       = { for name, queue in aws_sqs_queue.main : name => { arn = queue.arn, url = queue.url } }
}

output "queue_names" {
  value = { for name, queue in aws_sqs_queue.main : name => queue.name }
}

output "dead_letter_queue_names" {
  value = { for name, queue in aws_sqs_queue.dead_letter : name => queue.name }
}
