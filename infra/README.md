# infra

Terraform configuration for hosting [`apps/web`](../apps/web/README.md) on AWS Amplify Gen 3.

It creates one Amplify app, named `<project>-<environment>`, that builds and deploys from [GitHub](https://github.com/sandbox-kit/directory).

## Prerequisites

- [Terraform](https://developer.hashicorp.com/terraform/install) `1.17.3` or a later `1.17.x` release
- The Amplify Gen 3 GitHub App, installed for the `sandbox-kit` organization from the Amplify console. Installing it from GitHub doesn't connect it to the AWS account.
- An AWS CLI profile named `sandbox-directory`, or another profile passed as `aws_profile`

## Run

From the repository root:

```bash
terraform -chdir=infra init
terraform -chdir=infra plan
```

To choose another environment or AWS profile:

```bash
terraform -chdir=infra plan -var environment=staging -var aws_profile=<profile>
```

Review the plan, then create the resources:

```bash
terraform -chdir=infra apply
```

## Deployments

| Event                                                 | Amplify environment | URL                              |
| ----------------------------------------------------- | ------------------- | -------------------------------- |
| Pull request opened or updated, from any other branch | `preview`           | A preview URL, posted on the PR  |
| Push to `main`, including a merged pull request       | `production`        | The app's main `amplify.app` URL |

Pull requests from forks don't deploy. Connecting the repository doesn't deploy anything by itself; the first push to `main` after `apply` does.

Amplify builds with Vite directly instead of Nx, because the `@nx-go/nx-go` plugin needs Go.

The app has no Gen 3 backend (database or sign-in) in either environment. Gradual rollout, skew protection, and log delivery aren't configured, so Amplify's defaults apply.

## Variables

| Name          | Default             | Description                                                |
| ------------- | ------------------- | ---------------------------------------------------------- |
| `aws_profile` | `sandbox-directory` | AWS CLI profile to use.                                    |
| `aws_region`  | `ap-south-1`        | AWS region to deploy resources in.                         |
| `environment` | `production`        | Deployment environment, such as `staging` or `production`. |
| `project`     | `sandbox-directory` | Project name, used in resource names and tags.             |

To use a different profile every time, set it in `infra/terraform.tfvars`, which Git ignores:

```hcl
aws_profile = "<profile>"
```

## Providers

| Provider          | Used for                                                       |
| ----------------- | -------------------------------------------------------------- |
| `hashicorp/awscc` | Amplify Gen 3 resources, which `hashicorp/aws` doesn't include |
| `hashicorp/aws`   | Supporting resources, such as IAM roles                        |

## Modules

[`modules/amplify`](modules/amplify) creates an Amplify Gen 3 app and one IAM role, shared by all of its environments. Gen 3 requires the role, but it has no permissions. Without CloudWatch Logs access, Amplify can't save build logs.

The module uses the provider versions from the root `terraform.tf`. The public `aws-ia/amplify-app` module isn't used because it creates older Amplify Hosting apps, not Gen 3 apps.

## Tags

Every resource gets the default tags, plus any number of additional tags that describe it:

- **Default tags:** `Environment`, `Project`, and `Region`, defined in `locals.tf` and set on the `aws` provider.
- **Additional tags:** for example, `Service` for the area the resource belongs to, such as `web`, `backend`, or a specific backend service like `api`.

When you call a module, pass only the additional tags:

```hcl
tags = { Service = "web" }
```

The `aws` provider adds the default tags to its own resources. The `awscc` provider can't, so a module with `awscc` resources must merge them itself, as `modules/amplify` does:

```hcl
data "aws_default_tags" "this" {}

locals {
  tags = merge(data.aws_default_tags.this.tags, var.tags)
}
```

`awscc` resources expect tags as a list, so convert them:

```hcl
tags = [for key, value in local.tags : { key = key, value = value }]
```

## Files to commit

Commit the `.tf` files and `.terraform.lock.hcl`. Git ignores `.terraform/`, state, `*.tfplan`, and `*.tfvars` files. State and plan files can contain secrets, so never commit them.
