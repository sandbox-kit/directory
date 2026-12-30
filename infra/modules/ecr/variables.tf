variable "create_lifecycle_policy" {
  description = "Whether to delete old images automatically"
  type        = bool
  default     = true
}

variable "create_repository_policy" {
  description = "Whether to create a repository policy; needed only for read_access_arns and read_write_access_arns"
  type        = bool
  default     = false
}

variable "encryption_type" {
  description = "Encryption for stored images, AES256 or KMS; changing it replaces the repository and deletes its images"
  type        = string
  default     = "AES256"
}

variable "force_delete" {
  description = "Whether terraform destroy deletes the repository even if it contains images"
  type        = bool
  default     = true
}

variable "image_tag_mutability" {
  description = "Whether tags can be overwritten: MUTABLE, IMMUTABLE, MUTABLE_WITH_EXCLUSION, or IMMUTABLE_WITH_EXCLUSION"
  type        = string
  default     = "IMMUTABLE_WITH_EXCLUSION"
}

variable "image_tag_mutability_exclusions" {
  description = "Tags exempt from image_tag_mutability, with * as a wildcard; set to [] unless it ends in _WITH_EXCLUSION"
  type        = list(string)
  default     = ["latest"]
}

variable "kms_key_arn" {
  description = "KMS key to use when encryption_type is KMS; null uses the AWS managed key"
  type        = string
  default     = null
}

variable "max_image_count" {
  description = "Number of tagged images to keep; older ones are deleted"
  type        = number
  default     = 10
}

variable "read_access_arns" {
  description = "IAM ARNs that the repository policy lets pull images"
  type        = list(string)
  default     = []
}

variable "read_write_access_arns" {
  description = "IAM ARNs that the repository policy lets pull and push images"
  type        = list(string)
  default     = []
}

variable "repository_name" {
  description = "ECR repository name, such as project/service; changing it replaces the repository and deletes its images"
  type        = string
}

variable "repository_type" {
  description = "Repository visibility, private or public"
  type        = string
  default     = "private"
}

variable "scan_on_push" {
  description = "Whether to scan each image for known vulnerabilities when it's pushed"
  type        = bool
  default     = true
}

variable "tags" {
  description = "Additional tags for the module's resources; the default tags are added automatically"
  type        = map(string)
  default     = {}
}

variable "untagged_image_days" {
  description = "Days to keep untagged images before deleting them"
  type        = number
  default     = 14
}
