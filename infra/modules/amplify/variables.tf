variable "app_name" {
  description = "Amplify app name, used in its amplify.app URL; it can't be changed after the app is created"
  type        = string

  validation {
    condition     = can(regex("^[a-z0-9][a-z0-9-]{0,39}$", var.app_name))
    error_message = "App name must be 1-40 lowercase letters, digits, or hyphens, and start with a letter or digit."
  }
}

variable "build_config" {
  description = "Commands that build the web app from the repository root, and the directory they write to"
  type = object({
    install_command  = string
    build_command    = string
    output_directory = string
  })
}

variable "production_branch" {
  description = "Branch that deploys to production; changing it replaces the app"
  type        = string
  default     = "main"
}

variable "repository_url" {
  description = "HTTPS URL of the GitHub repository to deploy from"
  type        = string
}

variable "tags" {
  description = "Additional tags for the module's resources; the default tags are added automatically"
  type        = map(string)
}
