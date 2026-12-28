data "aws_caller_identity" "this" {}

data "aws_partition" "this" {}

data "aws_region" "this" {}

locals {
  partition  = data.aws_partition.this.partition
  account_id = data.aws_caller_identity.this.account_id
  region     = data.aws_region.this.region
  app_arn    = "arn:${local.partition}:amplifygen3:${local.region}:${local.account_id}:app/${var.app_name}"
}

# Only Amplify Gen 3 can use the role, and only for this app, in any of its environments.
data "aws_iam_policy_document" "assume_role" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["amplifygen3.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [local.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["${local.app_arn}/environment/*"]
    }
  }
}

# Gen 3 requires a role. It has no permissions for now.
resource "aws_iam_role" "this" {
  name               = "${var.app_name}-amplify"
  assume_role_policy = data.aws_iam_policy_document.assume_role.json
  tags               = var.tags
}
