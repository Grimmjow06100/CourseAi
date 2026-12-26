variable "name" { type = string }
variable "region" { type = string }
variable "alarm_email" { type = string }
variable "queue_names" { type = map(string) }
variable "dead_letter_queue_names" { type = map(string) }
variable "db_instance_id" { type = string }
variable "load_balancer_suffix" { type = string }
variable "target_group_suffix" { type = string }
variable "cluster_name" { type = string }
variable "api_running" { type = bool }

locals {
  load_balancer = { LoadBalancer = var.load_balancer_suffix }
  targets       = { LoadBalancer = var.load_balancer_suffix, TargetGroup = var.target_group_suffix }
  database      = { DBInstanceIdentifier = var.db_instance_id }

  alarms = merge(
    {
      for name, queue in var.dead_letter_queue_names : "${name}-dlq" => {
        description = "Messages wait in ${queue}. Read one and fix the cause before replaying it."
        namespace   = "AWS/SQS", metric = "ApproximateNumberOfMessagesVisible", dimensions = { QueueName = queue }
        statistic   = "Maximum", threshold = 0, periods = 1, missing = "notBreaching"
        comparison  = "GreaterThanThreshold"
      }
    },
    {
      commands-age = {
        description = "The oldest command has waited 15 minutes. Check the worker, then its capacity."
        namespace   = "AWS/SQS", metric = "ApproximateAgeOfOldestMessage", dimensions = { QueueName = var.queue_names.commands }
        statistic   = "Maximum", threshold = 900, periods = 1, missing = "notBreaching"
        comparison  = "GreaterThanThreshold"
      }
      results-age = {
        description = "The oldest result has waited 5 minutes. Check the API and the database."
        namespace   = "AWS/SQS", metric = "ApproximateAgeOfOldestMessage", dimensions = { QueueName = var.queue_names.results }
        statistic   = "Maximum", threshold = 300, periods = 1, missing = "notBreaching"
        comparison  = "GreaterThanThreshold"
      }
      api-errors = {
        description = "The API returned at least 5 server errors in 5 minutes."
        namespace   = "AWS/ApplicationELB", metric = "HTTPCode_Target_5XX_Count", dimensions = local.load_balancer
        statistic   = "Sum", threshold = 5, periods = 1, missing = "notBreaching"
        comparison  = "GreaterThanOrEqualToThreshold"
      }
      database-cpu = {
        description = "Database CPU above 80 % for 15 minutes."
        namespace   = "AWS/RDS", metric = "CPUUtilization", dimensions = local.database
        statistic   = "Average", threshold = 80, periods = 3, missing = "missing"
        comparison  = "GreaterThanThreshold"
      }
      database-storage = {
        description = "Less than 4 GiB of database storage left."
        namespace   = "AWS/RDS", metric = "FreeStorageSpace", dimensions = local.database
        statistic   = "Minimum", threshold = 4 * 1024 * 1024 * 1024, periods = 1, missing = "missing"
        comparison  = "LessThanThreshold"
      }
    },
    !var.api_running ? {} : {
      api-unavailable = {
        description = "No API task answers /health/ready."
        namespace   = "AWS/ApplicationELB", metric = "HealthyHostCount", dimensions = local.targets
        statistic   = "Maximum", threshold = 1, periods = 1, missing = "breaching"
        comparison  = "LessThanThreshold"
      }
    },
  )
}

resource "aws_sns_topic" "alarms" {
  name = "${var.name}-alarms"
}

resource "aws_sns_topic_subscription" "email" {
  count = var.alarm_email == null ? 0 : 1

  topic_arn = aws_sns_topic.alarms.arn
  protocol  = "email"
  endpoint  = var.alarm_email
}

resource "aws_cloudwatch_metric_alarm" "main" {
  for_each = local.alarms

  alarm_name          = "${var.name}-${each.key}"
  alarm_description   = each.value.description
  namespace           = each.value.namespace
  metric_name         = each.value.metric
  dimensions          = each.value.dimensions
  statistic           = each.value.statistic
  period              = 300
  evaluation_periods  = each.value.periods
  comparison_operator = each.value.comparison
  threshold           = each.value.threshold
  treat_missing_data  = each.value.missing
  alarm_actions       = [aws_sns_topic.alarms.arn]
  ok_actions          = [aws_sns_topic.alarms.arn]
}

resource "aws_cloudwatch_dashboard" "main" {
  dashboard_name = var.name

  dashboard_body = jsonencode({
    widgets = [
      for index, widget in [
        { title = "API requests and errors", stat = "Sum", metrics = [
          ["AWS/ApplicationELB", "RequestCount", "LoadBalancer", var.load_balancer_suffix],
          ["AWS/ApplicationELB", "HTTPCode_Target_4XX_Count", "LoadBalancer", var.load_balancer_suffix],
          ["AWS/ApplicationELB", "HTTPCode_Target_5XX_Count", "LoadBalancer", var.load_balancer_suffix],
        ] },
        { title = "API latency (p95)", stat = "p95", metrics = [
          ["AWS/ApplicationELB", "TargetResponseTime", "LoadBalancer", var.load_balancer_suffix],
        ] },
        { title = "Messages waiting", stat = "Maximum", metrics = [
          for queue in concat(values(var.queue_names), values(var.dead_letter_queue_names)) :
          ["AWS/SQS", "ApproximateNumberOfMessagesVisible", "QueueName", queue]
        ] },
        { title = "Age of the oldest message (s)", stat = "Maximum", metrics = [
          for queue in values(var.queue_names) : ["AWS/SQS", "ApproximateAgeOfOldestMessage", "QueueName", queue]
        ] },
        { title = "Service CPU (%)", stat = "Average", metrics = [
          for service in ["api", "worker"] :
          ["AWS/ECS", "CPUUtilization", "ClusterName", var.cluster_name, "ServiceName", service]
        ] },
        { title = "Service memory (%)", stat = "Average", metrics = [
          for service in ["api", "worker"] :
          ["AWS/ECS", "MemoryUtilization", "ClusterName", var.cluster_name, "ServiceName", service]
        ] },
        { title = "Database CPU (%)", stat = "Average", metrics = [
          ["AWS/RDS", "CPUUtilization", "DBInstanceIdentifier", var.db_instance_id],
        ] },
        { title = "Database connections", stat = "Maximum", metrics = [
          ["AWS/RDS", "DatabaseConnections", "DBInstanceIdentifier", var.db_instance_id],
        ] },
        ] : {
        type   = "metric"
        x      = index % 2 * 12
        y      = floor(index / 2) * 6
        width  = 12
        height = 6
        properties = {
          title   = widget.title
          stat    = widget.stat
          metrics = widget.metrics
          region  = var.region
          period  = 300
          view    = "timeSeries"
        }
      }
    ]
  })
}
