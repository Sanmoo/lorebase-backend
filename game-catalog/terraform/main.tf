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
    key          = "game-catalog/terraform.tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = var.aws_region
}

data "aws_caller_identity" "current" {}

# DynamoDB Table for Game Catalog
resource "aws_dynamodb_table" "game_catalog" {
  name         = "game-catalog-${terraform.workspace}"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "PK"
  range_key    = "SK"

  attribute {
    name = "PK"
    type = "S"
  }

  attribute {
    name = "SK"
    type = "S"
  }

  attribute {
    name = "GSI1PK"
    type = "S"
  }

  attribute {
    name = "GSI1SK"
    type = "S"
  }

  attribute {
    name = "GSI2PK"
    type = "S"
  }

  attribute {
    name = "GSI2SK"
    type = "S"
  }

  attribute {
    name = "GSI3PK"
    type = "S"
  }

  attribute {
    name = "GSI3SK"
    type = "S"
  }

  # GSI1: Genre index - for querying games by genre
  global_secondary_index {
    name            = "genre-index"
    hash_key        = "GSI1PK"
    range_key       = "GSI1SK"
    projection_type = "ALL"
  }

  # GSI2: Title index - for searching games by title
  global_secondary_index {
    name            = "title-index"
    hash_key        = "GSI2PK"
    range_key       = "GSI2SK"
    projection_type = "ALL"
  }

  # GSI3: Platform index - for querying games by platform
  global_secondary_index {
    name            = "platform-index"
    hash_key        = "GSI3PK"
    range_key       = "GSI3SK"
    projection_type = "ALL"
  }

  tags = {
    Name        = "game-catalog"
    Environment = terraform.workspace
    Project     = "lorebase"
  }

}

# IAM Role for Lambda execution
resource "aws_iam_role" "lambda_execution" {
  name = "game-catalog-lambda-execution-role-${terraform.workspace}"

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

# IAM Policy for DynamoDB access
resource "aws_iam_policy" "dynamodb_access" {
  name        = "game-catalog-dynamodb-access-${terraform.workspace}"
  description = "DynamoDB access policy for game-catalog Lambda"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "dynamodb:BatchGetItem",
          "dynamodb:GetItem",
          "dynamodb:PutItem",
          "dynamodb:Query",
          "dynamodb:DeleteItem"
        ]
        Resource = [
          aws_dynamodb_table.game_catalog.arn,
          "${aws_dynamodb_table.game_catalog.arn}/index/*"
        ]
      }
    ]
  })
}

# Attach DynamoDB policy to Lambda role
resource "aws_iam_role_policy_attachment" "dynamodb_access" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.dynamodb_access.arn
}

# Attach basic Lambda execution policy (CloudWatch logs)
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# CloudWatch Log Group for Lambda
resource "aws_cloudwatch_log_group" "game_catalog" {
  name              = "/aws/lambda/game-catalog-api-${terraform.workspace}"
  retention_in_days = 1
}

# Lambda Function
resource "aws_lambda_function" "game_catalog_api" {
  function_name    = "game-catalog-api-${terraform.workspace}"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 10
  memory_size      = 512
  filename         = "${path.module}/../bin/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/bootstrap.zip")

  environment {
    variables = {
      TABLE_NAME           = aws_dynamodb_table.game_catalog.name
      TWITCH_CLIENT_ID     = var.twitch_client_id
      TWITCH_CLIENT_SECRET = var.twitch_client_secret
      GAME_CACHE_TTL_DAYS  = "30"
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_cloudwatch_log_group.game_catalog
  ]

  tags = {
    Name        = "game-catalog-api-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

# Lambda Function URL with IAM authentication
resource "aws_lambda_function_url" "game_catalog" {
  function_name      = aws_lambda_function.game_catalog_api.function_name
  authorization_type = "AWS_IAM"
}

# Allow experience-bff Lambda to invoke this Function URL via IAM auth
resource "aws_lambda_permission" "function_url" {
  statement_id           = "AllowBFFInvoke"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.game_catalog_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_function" {
  statement_id  = "AllowBFFInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.game_catalog_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
}

# Allow user-tracking Lambda to invoke this Function URL via IAM auth
resource "aws_lambda_permission" "user_tracking_function_url" {
  statement_id           = "AllowUserTrackingInvokeUrl"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.game_catalog_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/user-tracking-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "user_tracking_invoke_function" {
  statement_id  = "AllowUserTrackingInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.game_catalog_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/user-tracking-lambda-execution-role-${terraform.workspace}"
}
