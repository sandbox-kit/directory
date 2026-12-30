output "ecr_repository_urls" {
  description = "ECR repository URL of each service"
  value = {
    api     = module.ecr_api.repository_url
    webhook = module.ecr_webhook.repository_url
    worker  = module.ecr_worker.repository_url
  }
}

output "web_app_name" {
  description = "Name of the Amplify app that hosts apps/web"
  value       = module.web.app_name
}
