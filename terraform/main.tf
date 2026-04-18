terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  # S3 Backend (optional - for team collaboration)
  # To enable, run first without backend, then:
  # terraform init -backend-config="bucket=lorebase-terraform-state-${var.aws_account_id}" \
  #   -backend-config="key=terraform.tfstate" \
  #   -backend-config="region=${var.region}" \
  #   -backend-config="dynamodb_table=terraform-locks"
}

provider "aws" {
  region = var.region

  default_tags {
    tags = {
      Project     = "lorebase"
      Environment = terraform.workspace
      ManagedBy   = "terraform"
    }
  }
}

# Local values
locals {
  lambda_functions = [
    "series-catalog-api",
    "user-tracking-api",
    "recommendation-api",
    "experience-bff-api"
  ]

  dynamodb_tables = [
    "series-catalog",
    "user-tracking"
  ]
}
