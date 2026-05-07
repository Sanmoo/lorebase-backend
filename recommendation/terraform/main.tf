terraform {
  required_version = ">= 1.5.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }

  backend "s3" {
    bucket       = "lorebase-terraform-state-<aws-account-id>"
    key          = "recommendation/terraform.tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = var.aws_region
}

data "aws_caller_identity" "current" {}

data "terraform_remote_state" "user_tracking" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "user-tracking/terraform.tfstate"
    region = "us-east-1"
  }
}

# IAM Role for Lambda execution
resource "aws_iam_role" "lambda_execution" {
  name = "recommendation-lambda-execution-role-${terraform.workspace}"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Action = "sts:AssumeRole"
        Effect = "Allow"
        Principal = {
          Service = "lambda.amazonaws.com"
        }
      }
    ]
  })
}

# IAM Policy for invoking UserTracking Lambda
resource "aws_iam_policy" "user_tracking_invoke" {
  name        = "recommendation-user-tracking-invoke-${terraform.workspace}"
  description = "Policy for recommendation Lambda to invoke UserTracking"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "lambda:InvokeFunctionUrl",
          "lambda:InvokeFunction"
        ]
        Resource = "*"
      }
    ]
  })
}

# Attach policy to Lambda role
resource "aws_iam_role_policy_attachment" "user_tracking_invoke" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.user_tracking_invoke.arn
}

# Attach basic Lambda execution policy (CloudWatch logs)
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# CloudWatch Log Group for Lambda
resource "aws_cloudwatch_log_group" "recommendation" {
  name              = "/aws/lambda/recommendation-api-${terraform.workspace}"
  retention_in_days = 14
}

# Lambda Function
resource "aws_lambda_function" "recommendation_api" {
  function_name    = "recommendation-api-${terraform.workspace}"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 10
  memory_size      = 512
  filename         = "${path.module}/../bin/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/bootstrap.zip")

  environment {
    variables = {
      USER_TRACKING_URL    = data.terraform_remote_state.user_tracking.outputs.lambda_function_url
      COGNITO_USER_POOL_ID = var.frontend_cognito_user_pool_id
      COGNITO_CLIENT_ID    = var.frontend_cognito_client_id
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_cloudwatch_log_group.recommendation
  ]

  tags = {
    Name        = "recommendation-api-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

# Lambda Function URL with IAM authentication
resource "aws_lambda_function_url" "recommendation" {
  function_name      = aws_lambda_function.recommendation_api.function_name
  authorization_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_url" {
  statement_id           = "AllowBFFInvokeUrl"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.recommendation_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_function" {
  statement_id  = "AllowBFFInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.recommendation_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
}
