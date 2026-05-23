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
    key          = "user-tracking/terraform.tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = var.aws_region
}

data "aws_caller_identity" "current" {}

locals {
  # QA E2E runs generate short write bursts that outpace target-tracking
  # autoscaling from 1 WCU. Keep non-QA workspaces unchanged.
  user_tracking_min_capacity = terraform.workspace == "qa" ? 5 : 1
  user_tracking_max_capacity = terraform.workspace == "qa" ? 20 : 5
  summary_debounce_seconds   = terraform.workspace == "qa" ? 1 : 30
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

data "terraform_remote_state" "movie_catalog" {
  backend   = "s3"
  workspace = terraform.workspace
  config = {
    bucket = "lorebase-terraform-state-<aws-account-id>"
    key    = "movie-catalog/terraform.tfstate"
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

# DynamoDB Table for User Tracking
resource "aws_dynamodb_table" "user_tracking" {
  name             = "user-tracking-${terraform.workspace}"
  billing_mode     = "PROVISIONED"
  read_capacity    = 1
  write_capacity   = 1
  hash_key         = "PK"
  range_key        = "SK"
  stream_enabled   = true
  stream_view_type = "NEW_IMAGE"

  ttl {
    attribute_name = "expiresAt"
    enabled        = true
  }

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

  # GSI1: series-index - for querying users by series
  global_secondary_index {
    name            = "series-index"
    hash_key        = "GSI1PK"
    range_key       = "GSI1SK"
    projection_type = "ALL"
    read_capacity   = 1
    write_capacity  = 1
  }

  # GSI2: status-index - for querying tracking entries by status
  global_secondary_index {
    name            = "status-index"
    hash_key        = "GSI2PK"
    range_key       = "GSI2SK"
    projection_type = "ALL"
    read_capacity   = 1
    write_capacity  = 1
  }

  # GSI3: public-user-updated-index - for public user tracking lists by update time
  global_secondary_index {
    name            = "public-user-updated-index"
    hash_key        = "GSI3PK"
    range_key       = "GSI3SK"
    projection_type = "ALL"
    read_capacity   = 1
    write_capacity  = 1
  }

  tags = {
    Name        = "user-tracking"
    Environment = terraform.workspace
    Project     = "lorebase"
  }

  # Application Auto Scaling owns provisioned throughput after creation.
  lifecycle {
    ignore_changes = [
      read_capacity,
      write_capacity,
    ]
  }
}

# ── Auto Scaling: user-tracking table ──

resource "aws_appautoscaling_target" "user_tracking_table_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

resource "aws_appautoscaling_target" "user_tracking_table_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

# ── Auto Scaling: user-tracking GSIs ──

resource "aws_appautoscaling_target" "user_tracking_gsi1_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/series-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

resource "aws_appautoscaling_target" "user_tracking_gsi1_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/series-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

resource "aws_appautoscaling_target" "user_tracking_gsi2_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/status-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

resource "aws_appautoscaling_target" "user_tracking_gsi2_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/status-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

resource "aws_appautoscaling_target" "user_tracking_gsi3_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/public-user-updated-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

resource "aws_appautoscaling_target" "user_tracking_gsi3_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/public-user-updated-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  min_capacity       = local.user_tracking_min_capacity
  max_capacity       = local.user_tracking_max_capacity
}

# ── Scaling policies: user-tracking table ──

resource "aws_appautoscaling_policy" "user_tracking_table_read" {
  name               = "user-tracking-table-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_table_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "user_tracking_table_write" {
  name               = "user-tracking-table-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_table_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

# ── Scaling policies: user-tracking GSIs ──

resource "aws_appautoscaling_policy" "user_tracking_gsi1_read" {
  name               = "user-tracking-gsi1-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/series-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_gsi1_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "user_tracking_gsi1_write" {
  name               = "user-tracking-gsi1-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/series-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_gsi1_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "user_tracking_gsi2_read" {
  name               = "user-tracking-gsi2-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/status-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_gsi2_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "user_tracking_gsi2_write" {
  name               = "user-tracking-gsi2-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/status-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_gsi2_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "user_tracking_gsi3_read" {
  name               = "user-tracking-gsi3-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/public-user-updated-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_gsi3_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "user_tracking_gsi3_write" {
  name               = "user-tracking-gsi3-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.user_tracking.name}/index/public-user-updated-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.user_tracking_gsi3_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

locals {
  lambda_assume_role_policy = jsonencode({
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

# IAM Role for API Lambda execution
resource "aws_iam_role" "lambda_execution" {
  name               = "user-tracking-lambda-execution-role-${terraform.workspace}"
  assume_role_policy = local.lambda_assume_role_policy
}

# IAM Role for summary worker Lambda execution
resource "aws_iam_role" "summary_worker_execution" {
  name               = "user-tracking-summary-worker-role-${terraform.workspace}"
  assume_role_policy = local.lambda_assume_role_policy
}

# IAM Policy for DynamoDB access
resource "aws_iam_policy" "dynamodb_access" {
  name        = "user-tracking-dynamodb-access-${terraform.workspace}"
  description = "DynamoDB access policy for user-tracking Lambda"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "dynamodb:GetItem",
          "dynamodb:BatchGetItem",
          "dynamodb:PutItem",
          "dynamodb:Query",
          "dynamodb:Scan",
          "dynamodb:UpdateItem",
          "dynamodb:DeleteItem"
        ]
        Resource = [
          aws_dynamodb_table.user_tracking.arn,
          "${aws_dynamodb_table.user_tracking.arn}/index/*"
        ]
      }
    ]
  })
}

# Attach DynamoDB policy to Lambda roles
resource "aws_iam_role_policy_attachment" "dynamodb_access" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.dynamodb_access.arn
}

resource "aws_iam_role_policy_attachment" "summary_worker_dynamodb_access" {
  role       = aws_iam_role.summary_worker_execution.name
  policy_arn = aws_iam_policy.dynamodb_access.arn
}

# Attach basic Lambda execution policy (CloudWatch logs)
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

resource "aws_iam_role_policy_attachment" "summary_worker_lambda_basic_execution" {
  role       = aws_iam_role.summary_worker_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# IAM Policy for invoking SeriesCatalog Lambda Function URL
resource "aws_iam_policy" "series_catalog_invoke" {
  name        = "user-tracking-series-catalog-invoke-${terraform.workspace}"
  description = "Policy for user-tracking Lambda to invoke SeriesCatalog Function URL"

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

# Attach policy to Lambda roles
resource "aws_iam_role_policy_attachment" "series_catalog_invoke" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.series_catalog_invoke.arn
}

resource "aws_iam_role_policy_attachment" "summary_worker_series_catalog_invoke" {
  role       = aws_iam_role.summary_worker_execution.name
  policy_arn = aws_iam_policy.series_catalog_invoke.arn
}

# Data source for MovieCatalog Lambda (defined in movie-catalog module's Terraform)
data "aws_lambda_function" "movie_catalog" {
  function_name = "movie-catalog-api-${terraform.workspace}"
}

# IAM Policy for invoking MovieCatalog Lambda Function URL
resource "aws_iam_policy" "movie_catalog_invoke" {
  name        = "user-tracking-movie-catalog-invoke-${terraform.workspace}"
  description = "Policy for user-tracking Lambda to invoke MovieCatalog Function URL"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "lambda:InvokeFunctionUrl",
          "lambda:InvokeFunction"
        ]
        Resource = data.aws_lambda_function.movie_catalog.arn
      }
    ]
  })
}

# Attach policy to Lambda roles
resource "aws_iam_role_policy_attachment" "movie_catalog_invoke" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.movie_catalog_invoke.arn
}

resource "aws_iam_role_policy_attachment" "summary_worker_movie_catalog_invoke" {
  role       = aws_iam_role.summary_worker_execution.name
  policy_arn = aws_iam_policy.movie_catalog_invoke.arn
}

# CloudWatch Log Group for Lambda
resource "aws_cloudwatch_log_group" "user_tracking" {
  name              = "/aws/lambda/user-tracking-api-${terraform.workspace}"
  retention_in_days = 1
}

resource "aws_sqs_queue" "summary_refresh_dlq" {
  name                      = "user-tracking-summary-refresh-dlq-${terraform.workspace}"
  message_retention_seconds = 1209600
  sqs_managed_sse_enabled   = true

  tags = {
    Name        = "user-tracking-summary-refresh-dlq-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

resource "aws_sqs_queue" "summary_refresh" {
  name                       = "user-tracking-summary-refresh-${terraform.workspace}"
  visibility_timeout_seconds = 1080
  message_retention_seconds  = 1209600
  sqs_managed_sse_enabled    = true
  redrive_policy = jsonencode({
    deadLetterTargetArn = aws_sqs_queue.summary_refresh_dlq.arn
    maxReceiveCount     = 5
  })

  tags = {
    Name        = "user-tracking-summary-refresh-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

resource "aws_iam_policy" "summary_refresh_queue_send" {
  name        = "user-tracking-summary-refresh-send-${terraform.workspace}"
  description = "Allow user-tracking API lambda to enqueue summary refresh messages"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = ["sqs:SendMessage"]
        Resource = aws_sqs_queue.summary_refresh.arn
      }
    ]
  })
}

resource "aws_iam_policy" "summary_refresh_queue_consume" {
  name        = "user-tracking-summary-refresh-consume-${terraform.workspace}"
  description = "Allow summary worker lambda to consume summary refresh messages"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "sqs:ReceiveMessage",
          "sqs:DeleteMessage",
          "sqs:GetQueueAttributes",
          "sqs:SendMessage"
        ]
        Resource = aws_sqs_queue.summary_refresh.arn
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "summary_refresh_queue_send" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.summary_refresh_queue_send.arn
}

resource "aws_iam_role_policy_attachment" "summary_refresh_queue_consume" {
  role       = aws_iam_role.summary_worker_execution.name
  policy_arn = aws_iam_policy.summary_refresh_queue_consume.arn
}

# Lambda Function
resource "aws_lambda_function" "user_tracking_api" {
  function_name    = "user-tracking-api-${terraform.workspace}"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 10
  memory_size      = 512
  filename         = "${path.module}/../bin/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/bootstrap.zip")

  environment {
    variables = {
      TABLE_NAME                     = aws_dynamodb_table.user_tracking.name
      SERIES_CATALOG_URL             = data.terraform_remote_state.series_catalog.outputs.lambda_function_url
      MOVIE_CATALOG_URL              = data.terraform_remote_state.movie_catalog.outputs.lambda_function_url
      SOCIAL_CONTEXT_URL             = data.terraform_remote_state.social_context.outputs.lambda_function_url
      COGNITO_USER_POOL_ID           = var.frontend_cognito_user_pool_id
      COGNITO_CLIENT_ID              = var.frontend_cognito_client_id
      SUMMARY_REFRESH_QUEUE_URL      = aws_sqs_queue.summary_refresh.url
      SUMMARY_DEBOUNCE_SECONDS       = tostring(local.summary_debounce_seconds)
      SUMMARY_RECOMPUTE_LOCK_SECONDS = "120"
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_iam_role_policy_attachment.dynamodb_access,
    aws_iam_role_policy_attachment.series_catalog_invoke,
    aws_iam_role_policy_attachment.movie_catalog_invoke,
    aws_iam_role_policy_attachment.summary_refresh_queue_send,
    aws_cloudwatch_log_group.user_tracking
  ]

  tags = {
    Name        = "user-tracking-api-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

resource "aws_cloudwatch_log_group" "summary_worker" {
  name              = "/aws/lambda/user-tracking-summary-worker-${terraform.workspace}"
  retention_in_days = 1
}

resource "aws_lambda_function" "summary_worker" {
  function_name    = "user-tracking-summary-worker-${terraform.workspace}"
  role             = aws_iam_role.summary_worker_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 180
  memory_size      = 512
  filename         = "${path.module}/../bin/summary-worker.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/summary-worker.zip")

  environment {
    variables = {
      TABLE_NAME                     = aws_dynamodb_table.user_tracking.name
      SERIES_CATALOG_URL             = data.terraform_remote_state.series_catalog.outputs.lambda_function_url
      MOVIE_CATALOG_URL              = data.terraform_remote_state.movie_catalog.outputs.lambda_function_url
      SUMMARY_REFRESH_QUEUE_URL      = aws_sqs_queue.summary_refresh.url
      SUMMARY_DEBOUNCE_SECONDS       = tostring(local.summary_debounce_seconds)
      SUMMARY_RECOMPUTE_LOCK_SECONDS = "120"
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.summary_worker_lambda_basic_execution,
    aws_iam_role_policy_attachment.summary_worker_dynamodb_access,
    aws_iam_role_policy_attachment.summary_worker_series_catalog_invoke,
    aws_iam_role_policy_attachment.summary_worker_movie_catalog_invoke,
    aws_iam_role_policy_attachment.summary_refresh_queue_consume,
    aws_cloudwatch_log_group.summary_worker
  ]

  tags = {
    Name        = "user-tracking-summary-worker-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

resource "aws_lambda_event_source_mapping" "summary_worker_sqs" {
  event_source_arn = aws_sqs_queue.summary_refresh.arn
  function_name    = aws_lambda_function.summary_worker.arn
  batch_size       = 1
  enabled          = true
}

# Lambda Function URL with IAM authentication
resource "aws_lambda_function_url" "user_tracking" {
  function_name      = aws_lambda_function.user_tracking_api.function_name
  authorization_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_url" {
  statement_id           = "AllowBFFInvokeUrl"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.user_tracking_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_function" {
  statement_id  = "AllowBFFInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.user_tracking_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
}

# EventBridge Bus for user-tracking events
resource "aws_cloudwatch_event_bus" "user_tracking" {
  name = "user-tracking-events-${terraform.workspace}"

  tags = {
    Name        = "user-tracking-events-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

# Allow recommendation Lambda to invoke this Function URL via IAM auth
resource "aws_lambda_permission" "recommendation_function_url" {
  statement_id           = "AllowRecommendationInvokeUrl"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.user_tracking_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/recommendation-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "recommendation_invoke_function" {
  statement_id  = "AllowRecommendationInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.user_tracking_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/recommendation-lambda-execution-role-${terraform.workspace}"
}
