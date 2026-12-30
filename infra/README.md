# infra

Terraform configuration for hosting [`apps/web`](../apps/web/README.md) on AWS Amplify Gen 3, and for the Amazon ECR repositories that store the backend service images.

For the web app, it creates one Amplify app, named after the `project` variable, that builds and deploys from [GitHub](https://github.com/sandbox-kit/directory). With the default variables, that app is `sandbox-directory`.

## Current setup

Terraform manages these AWS resources, all in `ap-south-1` by default:

| Resource          | Type                    | Default name                                   | Purpose                                  |
| ----------------- | ----------------------- | ---------------------------------------------- | ---------------------------------------- |
| Amplify Gen 3 app | `awscc_amplifygen3_app` | `sandbox-directory`                            | Builds and hosts `apps/web`              |
| IAM role          | `aws_iam_role`          | `sandbox-directory-amplify`                    | Role that Gen 3 requires; no permissions |
| ECR repositories  | `aws_ecr_repository`    | `sandbox-directory/api`, `/webhook`, `/worker` | Store one service's images each          |

Nothing runs the backend services yet: this configuration only stores images for `api`, `webhook`, and `worker`. `discovery`, the database, and a custom domain aren't part of it.

### Build

Amplify builds from the repository root, where the pnpm lock file is:

| Setting          | Value                                          |
| ---------------- | ---------------------------------------------- |
| Install command  | `pnpm install --frozen-lockfile`               |
| Build command    | `pnpm --filter @directory/web exec vite build` |
| Output directory | `dist/apps/web`                                |

It runs Vite directly instead of Nx, because the `@nx-go/nx-go` plugin needs Go.

### Files

| Path                                 | Contents                                                                                                   |
| ------------------------------------ | ---------------------------------------------------------------------------------------------------------- |
| [`main.tf`](main.tf)                 | Calls the `amplify` module with the repository and build settings, and the `ecr` module once per service   |
| [`variables.tf`](variables.tf)       | Input variables and their defaults                                                                         |
| [`locals.tf`](locals.tf)             | Default tags                                                                                               |
| [`providers.tf`](providers.tf)       | AWS profile, region, and default tags for the providers                                                    |
| [`terraform.tf`](terraform.tf)       | Terraform and provider version constraints                                                                 |
| [`outputs.tf`](outputs.tf)           | `web_app_name`, the name of the Amplify app, and `ecr_repository_urls`, the repository URL of each service |
| [`modules/amplify`](modules/amplify) | The Amplify app and its IAM role                                                                           |
| [`modules/ecr`](modules/ecr)         | One ECR repository and its cleanup rules                                                                   |

### State

State is stored locally in `infra/terraform.tfstate`; there is no remote backend. Only the machine that ran `apply` knows what exists, so don't delete that file while resources are deployed. Move state to a remote backend before anyone else, or CI, applies this configuration.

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

Review the plan, then create the resources:

```bash
terraform -chdir=infra apply
```

To use another AWS profile, pass it to every command:

```bash
terraform -chdir=infra plan -var aws_profile=<profile>
```

### Set the environment tag

`environment` only sets the `Environment` tag, and defaults to `staging`. It isn't part of any resource name. To use another value, pass it to `plan` and `apply`:

```bash
terraform -chdir=infra plan -var environment=production
```

> [!WARNING]
> Applying a different `environment` retags the current app and role; it doesn't create a second set. To run staging and production side by side, give each its own state and its own `project` value or AWS account, so their names don't clash.
>
> Changing `project` replaces the app and role, because an app can't be renamed. It also replaces the ECR repositories and deletes their images. The site's URL changes too.

### Destroy

Preview what would be deleted, then delete it:

```bash
terraform -chdir=infra plan -destroy
terraform -chdir=infra destroy
```

This deletes the Amplify app and the IAM role, and takes the site offline. It also deletes the ECR repositories **and every image in them**. It doesn't affect the GitHub repository, the Amplify GitHub App, or anything created outside this configuration.

## Deployments

The Terraform `environment` variable and Amplify environments are separate. `environment` only sets a tag. The app always has the same two Amplify environments, `preview` and `production`, and deploys `main` to `production` even when it's tagged `staging`.

| Event                                                 | Amplify environment | URL                              |
| ----------------------------------------------------- | ------------------- | -------------------------------- |
| Pull request opened or updated, from any other branch | `preview`           | A preview URL, posted on the PR  |
| Push to `main`, including a merged pull request       | `production`        | The app's main `amplify.app` URL |

Pull requests from forks don't deploy. Connecting the repository doesn't deploy anything by itself; the first push to `main` after `apply` does.

The app has no Gen 3 backend (database or sign-in) in either environment. Gradual rollout, skew protection, and log delivery aren't configured, so Amplify's defaults apply.

## Variables

| Name          | Default             | Description                                                                          |
| ------------- | ------------------- | ------------------------------------------------------------------------------------ |
| `aws_profile` | `sandbox-directory` | AWS CLI profile to use.                                                              |
| `aws_region`  | `ap-south-1`        | AWS region to deploy resources in.                                                   |
| `environment` | `staging`           | Deployment environment for the `Environment` tag, such as `staging` or `production`. |
| `project`     | `sandbox-directory` | Project name, used in resource names and tags.                                       |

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

[`modules/amplify`](modules/amplify) creates an Amplify Gen 3 app and one IAM role, shared by both of its Amplify environments. Only Amplify Gen 3 can assume the role, and only for this app. Gen 3 requires the role, but it has no permissions. Without CloudWatch Logs access, Amplify can't save build logs.

The module uses the provider versions from the root `terraform.tf`. The public `aws-ia/amplify-app` module isn't used because it creates older Amplify Hosting apps, not Gen 3 apps.

[`modules/ecr`](modules/ecr) creates one private ECR repository, using the public [`terraform-aws-modules/ecr`](https://registry.terraform.io/modules/terraform-aws-modules/ecr/aws/latest) module:

- **Tags:** `latest` can be overwritten. Every other tag is permanent, so give each image a unique tag, such as its Git commit, to be able to roll back to it.
- **Cleanup:** ECR keeps the newest 10 tagged images, and deletes untagged images after 14 days.
- **Scanning:** each image gets a free basic scan when it's pushed.
- **Encryption:** AES256, with keys managed by AWS.
- **Access:** only IAM identities in the same AWS account that have ECR permissions.

These are the defaults. To change one for a single service, set the variable from [`variables.tf`](modules/ecr/variables.tf) in that service's block in `main.tf`:

```hcl
module "ecr_api" {
  source = "./modules/ecr"

  repository_name = "${var.project}/api"
  max_image_count = 30
  tags            = { Service = "api" }
}
```

To add a repository for another service, add another `ecr_<service>` block, and its URL to `ecr_repository_urls` in `outputs.tf`.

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
