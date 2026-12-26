variable "name" { type = string }
variable "region" { type = string }
variable "vpc_id" { type = string }
variable "subnet_ids" { type = list(string) }
variable "instance_class" { type = string }
variable "multi_az" { type = bool }
variable "backup_retention_days" { type = number }
variable "protected" { type = bool }
variable "api_db_password_version" { type = number }

locals {
  database_name = "course_ai"
  ca_name       = "RSA2048 G1"
}

resource "aws_db_subnet_group" "main" {
  name       = var.name
  subnet_ids = var.subnet_ids
}

# The application module opens the port to the API and to the migration task.
resource "aws_security_group" "database" {
  name        = "${var.name}-database"
  description = "PostgreSQL"
  vpc_id      = var.vpc_id
}

resource "aws_db_parameter_group" "main" {
  name_prefix = "${var.name}-"
  family      = "postgres18"

  parameter {
    name  = "rds.force_ssl"
    value = "1"
  }

  lifecycle {
    create_before_destroy = true
  }
}

resource "aws_db_instance" "main" {
  identifier     = var.name
  engine         = "postgres"
  engine_version = "18.3" # Same version as backend/api/compose.yaml.
  instance_class = var.instance_class
  db_name        = local.database_name

  # Owns the schema and runs the migrations. RDS creates and rotates its password.
  username                    = "course_ai_admin"
  manage_master_user_password = true

  storage_type          = "gp3"
  allocated_storage     = 20
  max_allocated_storage = 100
  storage_encrypted     = true

  multi_az               = var.multi_az
  db_subnet_group_name   = aws_db_subnet_group.main.name
  vpc_security_group_ids = [aws_security_group.database.id]
  publicly_accessible    = false
  parameter_group_name   = aws_db_parameter_group.main.name
  ca_cert_identifier     = "rds-ca-rsa2048-g1"

  backup_retention_period    = var.backup_retention_days
  copy_tags_to_snapshot      = true
  auto_minor_version_upgrade = false
  deletion_protection        = var.protected
  skip_final_snapshot        = !var.protected
  final_snapshot_identifier  = "${var.name}-final"
}

# Role used by the API: it reads and writes rows but cannot change the schema.
# The migration task creates it in PostgreSQL with this password.
ephemeral "random_password" "api" {
  length  = 40
  special = false
}

resource "aws_secretsmanager_secret" "api_password" {
  name                    = "${var.name}/api-db-password"
  description             = "Password of the course_ai_api PostgreSQL role"
  recovery_window_in_days = var.protected ? 30 : 0
}

resource "aws_secretsmanager_secret_version" "api_password" {
  secret_id                = aws_secretsmanager_secret.api_password.id
  secret_string_wo         = ephemeral.random_password.api.result
  secret_string_wo_version = var.api_db_password_version
}

# Root certificate that signs the RDS servers of the region. Java does not know it.
data "http" "rds_ca" {
  url = "https://truststore.pki.rds.amazonaws.com/${var.region}/${var.region}-bundle.pem"
}

data "tls_certificate" "rds_ca" {
  content = data.http.rds_ca.response_body
}

output "instance_id" {
  value = aws_db_instance.main.identifier
}

output "connection" {
  value = {
    # The driver checks the server's certificate and host name against DB_CA_CERTIFICATE.
    jdbc_url = join("", [
      "jdbc:postgresql://${aws_db_instance.main.address}:${aws_db_instance.main.port}/${local.database_name}",
      "?sslmode=verify-full",
      "&sslfactory=org.postgresql.ssl.SingleCertValidatingFactory",
      "&sslfactoryarg=env:DB_CA_CERTIFICATE",
    ])
    ca_certificate = one([
      for certificate in data.tls_certificate.rds_ca.certificates : certificate.cert_pem
      if strcontains(certificate.subject, local.ca_name)
    ])
    port                    = aws_db_instance.main.port
    security_group_id       = aws_security_group.database.id
    admin_username          = aws_db_instance.main.username
    admin_secret_arn        = aws_db_instance.main.master_user_secret[0].secret_arn
    api_username            = "course_ai_api"
    api_password_secret_arn = aws_secretsmanager_secret_version.api_password.secret_id
  }
}
