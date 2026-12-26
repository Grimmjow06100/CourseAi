# Plans a whole environment without an AWS account.

mock_provider "aws" {
  mock_data "aws_availability_zones" {
    defaults = { names = ["eu-north-1a", "eu-north-1b", "eu-north-1c"] }
  }
  mock_data "aws_iam_policy_document" {
    defaults = { json = "{}" }
  }
}

mock_provider "aws" {
  alias = "us_east_1"
}

mock_provider "http" {}
mock_provider "random" {}
mock_provider "tls" {}

variables {
  aws_account_id        = "123456789012"
  region                = "eu-north-1"
  environment           = "dev"
  route53_zone_name     = "example.com"
  app_domain            = "app.dev.example.com"
  api_domain            = "api.dev.example.com"
  cognito_domain_prefix = "course-ai-dev-test"
  openai_model          = "test-model"
}

run "foundation_without_images" {
  command = plan

  assert {
    condition     = output.frontend_environment.VITE_COGNITO_REDIRECT_URI == "https://app.dev.example.com/callback"
    error_message = "The SPA must come back to its own origin after the login."
  }
}

run "complete_production" {
  command = plan

  variables {
    environment            = "prod"
    nat_gateway_per_az     = true
    db_multi_az            = true
    migration_image_digest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
    api_image_digest       = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
    worker_image_digest    = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
  }
}

run "tags_are_refused" {
  command = plan

  variables {
    api_image_digest = "latest"
  }

  expect_failures = [var.api_image_digest]
}
