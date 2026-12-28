# infra

Terraform configuration for hosting [`apps/web`](../apps/web/README.md) on AWS Amplify Gen 3.

> **Status:** Only the providers, variables, and tags are set up. No AWS resources are defined yet.

## Prerequisites

- [Terraform](https://developer.hashicorp.com/terraform/install) `1.17.3` or a later `1.17.x` release
- An [AWS CLI](https://aws.amazon.com/cli/) profile named `sandbox-directory`, or another profile passed as `aws_profile`

## Run

From the repository root:

```bash
terraform -chdir=infra init
terraform -chdir=infra plan
```

To choose another environment or AWS profile:

```bash
terraform -chdir=infra plan -var environment=production -var aws_profile=<profile>
```


## Variables

| Name          | Default             | Description                                                |
| ------------- | ------------------- | ---------------------------------------------------------- |
| `aws_profile` | `sandbox-directory` | AWS CLI profile to use.                                    |
| `aws_region`  | `ap-south-1`        | AWS region to deploy resources in.                         |
| `environment` | `staging`           | Deployment environment, such as `staging` or `production`. |
| `project`     | `sandbox-directory` | Project name, used in resource tags.                       |

To use a different profile every time, set it in `infra/terraform.tfvars`, which Git ignores:

```hcl
aws_profile = "<profile>"
```

## Providers

| Provider          | Used for                                                       |
| ----------------- | -------------------------------------------------------------- |
| `hashicorp/awscc` | Amplify Gen 3 resources, which `hashicorp/aws` doesn't include |
| `hashicorp/aws`   | Supporting resources, such as IAM roles                        |

## Tags

`locals.tf` defines the `Environment` and `Project` tags. The `aws` provider adds them to every resource that supports tags.

The `awscc` provider has no default tags, so set them on each resource:

```hcl
tags = [for key, value in local.default_tags : { key = key, value = value }]
```

## Files to commit

Commit the `.tf` files and `.terraform.lock.hcl`. Git ignores `.terraform/`, state, `*.tfplan`, and `*.tfvars` files. State and plan files can contain secrets, so never commit them.
