provider "aws" {
  profile = var.aws_profile
  region  = var.aws_region

  default_tags {
    tags = local.default_tags
  }
}

# awscc has no default_tags, so modules merge them into each awscc resource.
provider "awscc" {
  profile = var.aws_profile
  region  = var.aws_region
}
