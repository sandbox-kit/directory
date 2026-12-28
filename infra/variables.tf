variable "aws_profile" {
  description = "AWS CLI profile to use"
  type        = string
  default     = "sandbox-directory"
}

variable "aws_region" {
  description = "AWS region to deploy resources in"
  type        = string
  default     = "ap-south-1"
}

variable "environment" {
  description = "Deployment environment for the Environment tag, such as staging or production"
  type        = string
  default     = "staging"
}

variable "project" {
  description = "Project name, used in resource names and tags"
  type        = string
  default     = "sandbox-directory"
}
