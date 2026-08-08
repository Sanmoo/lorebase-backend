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
    key          = "experience-bff/terraform.tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = var.aws_region
}

data "terraform_remote_state" "series_catalog" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "series-catalog/terraform.tfstate"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "user_tracking" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "user-tracking/terraform.tfstate"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "recommendation" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "recommendation/terraform.tfstate"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "movie_catalog" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "movie-catalog/terraform.tfstate"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "game_catalog" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "game-catalog/terraform.tfstate"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "book_catalog" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "book-catalog/terraform.tfstate"
    region = "us-east-1"
  }
}

data "terraform_remote_state" "social_context" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "social-context/terraform.tfstate"
    region = "us-east-1"
  }
}

# IAM Role for Lambda execution
resource "aws_iam_role" "lambda_execution" {
  name = "experience-bff-lambda-execution-role-${terraform.workspace}"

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

# IAM Policy for invoking domain context Lambda Function URLs
resource "aws_iam_policy" "lambda_invoke_url" {
  name        = "experience-bff-lambda-invoke-url-${terraform.workspace}"
  description = "Policy for experience-bff Lambda to invoke domain context Lambda Function URLs"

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

# Attach Lambda invoke policy to Lambda role
resource "aws_iam_role_policy_attachment" "lambda_invoke_url" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.lambda_invoke_url.arn
}

# IAM Policy for invoking SocialContext Lambda
resource "aws_iam_policy" "social_context_invoke" {
  name        = "experience-bff-social-context-invoke-${terraform.workspace}"
  description = "Policy for experience-bff Lambda to invoke SocialContext"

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

resource "aws_iam_role_policy_attachment" "social_context_invoke" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.social_context_invoke.arn
}

# Attach basic Lambda execution policy (CloudWatch logs)
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# CloudWatch Log Group for Lambda
resource "aws_cloudwatch_log_group" "experience_bff" {
  name              = "/aws/lambda/experience-bff-api-${terraform.workspace}"
  retention_in_days = 1
}

# Lambda Function
resource "aws_lambda_function" "experience_bff_api" {
  function_name    = "experience-bff-api-${terraform.workspace}"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 10
  memory_size      = 512
  filename         = "${path.module}/../bin/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/bootstrap.zip")

  environment {
    variables = {
      COGNITO_USER_POOL_ID = var.frontend_cognito_user_pool_id
      COGNITO_CLIENT_ID    = var.frontend_cognito_client_id
      SERIES_CATALOG_URL   = data.terraform_remote_state.series_catalog.outputs.lambda_function_url
      USER_TRACKING_URL    = data.terraform_remote_state.user_tracking.outputs.lambda_function_url
      RECOMMENDATION_URL   = data.terraform_remote_state.recommendation.outputs.lambda_function_url
      MOVIE_CATALOG_URL    = data.terraform_remote_state.movie_catalog.outputs.lambda_function_url
      GAME_CATALOG_URL     = data.terraform_remote_state.game_catalog.outputs.lambda_function_url
      BOOK_CATALOG_URL     = data.terraform_remote_state.book_catalog.outputs.lambda_function_url
      SOCIAL_CONTEXT_URL   = data.terraform_remote_state.social_context.outputs.lambda_function_url
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_cloudwatch_log_group.experience_bff
  ]

  tags = {
    Name        = "experience-bff-api-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

# Lambda permission for API Gateway to invoke Lambda
resource "aws_lambda_permission" "api_gateway" {
  statement_id  = "AllowAPIGatewayInvoke"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.experience_bff_api.function_name
  principal     = "apigateway.amazonaws.com"
  source_arn    = "${aws_apigatewayv2_api.experience_bff.execution_arn}/*/*"
}

# API Gateway HTTP API
resource "aws_apigatewayv2_api" "experience_bff" {
  name          = "experience-bff-api-${terraform.workspace}"
  protocol_type = "HTTP"

  cors_configuration {
    allow_origins  = ["*"]
    allow_methods  = ["GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"]
    allow_headers  = ["authorization", "content-type", "x-request-id"]
    expose_headers = ["x-request-id"]
    max_age        = 300
  }
}

# API Gateway Stage
resource "aws_apigatewayv2_stage" "experience_bff" {
  api_id      = aws_apigatewayv2_api.experience_bff.id
  name        = "$default"
  auto_deploy = true

  access_log_settings {
    destination_arn = aws_cloudwatch_log_group.api_gateway.arn
    format = jsonencode({
      requestId          = "$context.requestId"
      ip                 = "$context.identity.sourceIp"
      requestTime        = "$context.requestTime"
      httpMethod         = "$context.httpMethod"
      routeKey           = "$context.routeKey"
      status             = "$context.status"
      responseLength     = "$context.responseLength"
      integrationLatency = "$context.integrationLatency"
    })
  }
}

# CloudWatch Log Group for API Gateway
resource "aws_cloudwatch_log_group" "api_gateway" {
  name              = "/aws/apigateway/experience-bff-api-${terraform.workspace}"
  retention_in_days = 1
}

# API Gateway Integration with Lambda
resource "aws_apigatewayv2_integration" "experience_bff" {
  api_id                 = aws_apigatewayv2_api.experience_bff.id
  integration_type       = "AWS_PROXY"
  integration_uri        = aws_lambda_function.experience_bff_api.invoke_arn
  integration_method     = "POST"
  payload_format_version = "2.0"
  timeout_milliseconds   = 10000
}

# API Gateway Route - catch-all proxy
resource "aws_apigatewayv2_route" "experience_bff_proxy" {
  api_id    = aws_apigatewayv2_api.experience_bff.id
  route_key = "ANY /{proxy+}"
  target    = "integrations/${aws_apigatewayv2_integration.experience_bff.id}"
}

# API Gateway Route - root path
resource "aws_apigatewayv2_route" "experience_bff_root" {
  api_id    = aws_apigatewayv2_api.experience_bff.id
  route_key = "ANY /"
  target    = "integrations/${aws_apigatewayv2_integration.experience_bff.id}"
}
