module "this" {
  source  = "terraform-aws-modules/ecr/aws"
  version = "~> 3.2"

  repository_name         = var.repository_name
  repository_type         = var.repository_type
  repository_force_delete = var.force_delete

  repository_encryption_type    = var.encryption_type
  repository_kms_key            = var.kms_key_arn
  repository_image_scan_on_push = var.scan_on_push

  repository_image_tag_mutability = var.image_tag_mutability
  repository_image_tag_mutability_exclusion_filter = [
    for tag in var.image_tag_mutability_exclusions : {
      filter      = tag
      filter_type = "WILDCARD"
    }
  ]

  attach_repository_policy = var.create_repository_policy
  create_repository_policy = var.create_repository_policy

  repository_read_access_arns       = var.read_access_arns
  repository_read_write_access_arns = var.read_write_access_arns

  create_lifecycle_policy = var.create_lifecycle_policy
  repository_lifecycle_policy = jsonencode({
    rules = [
      {
        rulePriority = 1
        description  = "Keep the newest ${var.max_image_count} tagged images"
        selection = {
          tagStatus      = "tagged"
          tagPatternList = ["*"]
          countType      = "imageCountMoreThan"
          countNumber    = var.max_image_count
        }
        action = { type = "expire" }
      },
      {
        rulePriority = 2
        description  = "Delete untagged images after ${var.untagged_image_days} days"
        selection = {
          tagStatus   = "untagged"
          countType   = "sinceImagePushed"
          countUnit   = "days"
          countNumber = var.untagged_image_days
        }
        action = { type = "expire" }
      }
    ]
  })

  tags = var.tags
}
