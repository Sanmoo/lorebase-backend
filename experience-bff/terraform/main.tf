terraform {
  required_version = ">= 1.5.0"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

# Cognito User Pool for Authentication
resource "aws_cognito_user_pool" "experience_bff" {
  name = "experience-bff-user-pool"

  password_policy {
    minimum_length                   = 8
    require_lowercase                = true
    require_numbers                  = true
    require_symbols                  = false
    require_uppercase                = true
    temporary_password_validity_days = 7
  }

  auto_verified_attributes = ["email"]

  account_recovery_setting {
    recovery_mechanism {
      name     = "verified_email"
      priority = 1
    }
  }

  email_configuration {
    email_sending_account = "COGNITO_DEFAULT"
  }

  tags = {
    Name        = "experience-bff-user-pool"
    Environment = "production"
    Project     = "lorebase"
  }
}

# Cognito User Pool Client
resource "aws_cognito_user_pool_client" "experience_bff" {
  name                                 = "experience-bff-client"
  user_pool_id                         = aws_cognito_user_pool.experience_bff.id
  generate_secret                      = false
  explicit_auth_flows                  = ["ALLOW_USER_SRP_AUTH", "ALLOW_REFRESH_TOKEN_AUTH", "ALLOW_USER_PASSWORD_AUTH"]
  prevent_user_existence_errors        = "ENABLED"
  enable_token_revocation              = true
  allowed_oauth_flows                  = ["code", "implicit"]
  allowed_oauth_scopes                 = ["openid", "email", "profile"]
  callback_urls                        = var.cognito_callback_urls
  logout_urls                          = var.cognito_logout_urls
  supported_identity_providers         = ["COGNITO"]
  allowed_oauth_flows_user_pool_client = true
}

# IAM Role for Lambda execution
resource "aws_iam_role" "lambda_execution" {
  name = "experience-bff-lambda-execution-role"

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

# IAM Policy for invoking domain context Lambda functions
resource "aws_iam_policy" "lambda_invoke" {
  name        = "experience-bff-lambda-invoke"
  description = "Policy for experience-bff Lambda to invoke domain context Lambdas"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "lambda:InvokeFunction",
          "lambda:InvokeFunctionUrl"
        ]
        Resource = "*"
      }
    ]
  })
}

# Attach Lambda invoke policy to Lambda role
resource "aws_iam_role_policy_attachment" "lambda_invoke" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.lambda_invoke.arn
}

# Attach basic Lambda execution policy (CloudWatch logs)
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# CloudWatch Log Group for Lambda
resource "aws_cloudwatch_log_group" "experience_bff" {
  name              = "/aws/lambda/experience-bff-api"
  retention_in_days = 14
}

# Lambda Function
resource "aws_lambda_function" "experience_bff_api" {
  function_name    = "experience-bff-api"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 10
  memory_size      = 512
  filename         = "${path.module}/../bin/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/bootstrap.zip")

  environment {
    variables = {
      COGNITO_USER_POOL_ID = aws_cognito_user_pool.experience_bff.id
      COGNITO_CLIENT_ID    = aws_cognito_user_pool_client.experience_bff.id
      SERIES_CATALOG_URL   = var.series_catalog_url
      USER_TRACKING_URL    = var.user_tracking_url
      RECOMMENDATION_URL   = var.recommendation_url
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_cloudwatch_log_group.experience_bff
  ]

  tags = {
    Name        = "experience-bff-api"
    Environment = "production"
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
  name          = "experience-bff-api"
  protocol_type = "HTTP"

  cors_configuration {
    allow_origins  = var.cors_allowed_origins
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
  name              = "/aws/apigateway/experience-bff-api"
  retention_in_days = 14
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
