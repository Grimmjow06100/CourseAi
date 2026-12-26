output "cluster_name" {
  value = aws_ecs_cluster.main.name
}

output "cluster_arn" {
  value = aws_ecs_cluster.main.arn
}

output "api_security_group_id" {
  value = aws_security_group.api.id
}

output "service_log_group" {
  value = aws_cloudwatch_log_group.service.name
}

output "openai_secret_name" {
  value = aws_secretsmanager_secret.openai.name
}

output "migration_family" {
  value = "${var.name}-migration"
}

output "migration_execution_role_arn" {
  value = aws_iam_role.execution["migration"].arn
}

output "load_balancer_suffix" {
  value = aws_lb.api.arn_suffix
}

output "target_group_suffix" {
  value = aws_lb_target_group.api.arn_suffix
}
