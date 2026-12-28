output "app_arn" {
  description = "ARN of the Amplify app"
  value       = awscc_amplifygen3_app.this.app_arn
}

output "app_name" {
  description = "Name of the Amplify app"
  value       = awscc_amplifygen3_app.this.app_name
}
