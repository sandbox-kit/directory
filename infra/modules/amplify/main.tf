# awscc has no default_tags, so read them from the aws provider.
data "aws_default_tags" "this" {}

locals {
  tags = merge(data.aws_default_tags.this.tags, var.tags)
}

# No backend block: neither environment needs a Gen 3 database or sign-in.
resource "awscc_amplifygen3_app" "this" {
  app_name = var.app_name

  source_config = {
    git_hub_source = {
      repository_url    = var.repository_url
      production_branch = var.production_branch
    }
  }

  web = {
    build_config = var.build_config
  }

  # Every pull request from a branch in this repository gets a preview.
  preview_environment = {
    environment_role_arn = aws_iam_role.this.arn

    source_config = {
      git_source = {
        branch_match_patterns     = ["*", "!${var.production_branch}"]
        deployment_trigger_events = ["PULL_REQUEST"]
      }
    }
  }

  # Every push to the production branch, including merges, goes live.
  production_environment = {
    environment_role_arn = aws_iam_role.this.arn

    source_config = {
      git_source = {
        branch_match_patterns     = [var.production_branch]
        deployment_trigger_events = ["PUSH"]
      }
    }
  }

  tags = [for key, value in local.tags : { key = key, value = value }]
}
