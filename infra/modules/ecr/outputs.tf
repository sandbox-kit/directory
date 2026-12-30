output "repository_arn" {
  description = "ARN of the ECR repository"
  value       = module.this.repository_arn
}

output "repository_url" {
  description = "URL to push images to and pull them from"
  value       = module.this.repository_url
}
