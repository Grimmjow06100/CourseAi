output "state_bucket" {
  value = aws_s3_bucket.state.bucket
}

output "repository_urls" {
  value = { for name, repository in aws_ecr_repository.main : name => repository.repository_url }
}
