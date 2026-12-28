terraform {
  required_version = "~> 1.17.3"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.75"
    }

    # Amplify Gen 3 resources exist only in awscc, not in hashicorp/aws.
    awscc = {
      source  = "hashicorp/awscc"
      version = "~> 1.112"
    }
  }
}
