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
    key          = "social-context/terraform.tfstate"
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

# DynamoDB Table for Social Context
resource "aws_dynamodb_table" "social_context" {
  name           = "social-context-${terraform.workspace}"
  billing_mode   = "PROVISIONED"
  read_capacity  = 1
  write_capacity = 1
  hash_key       = "PK"
  range_key      = "SK"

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

  # GSI: followed-index - for querying follows by user
  global_secondary_index {
    name            = "followed-index"
    hash_key        = "GSI1PK"
    range_key       = "GSI1SK"
    projection_type = "ALL"
    read_capacity   = 1
    write_capacity  = 1
  }

  # GSI: activity-by-user-index - for querying profile activity by user
  global_secondary_index {
    name            = "activity-by-user-index"
    hash_key        = "GSI2PK"
    range_key       = "GSI2SK"
    projection_type = "ALL"
    read_capacity   = 1
    write_capacity  = 1
  }

  tags = {
    Name        = "social-context"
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

# ── Auto Scaling: social-context table ──

resource "aws_appautoscaling_target" "social_context_table_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "social_context_table_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

# ── Auto Scaling: social-context GSI ──

resource "aws_appautoscaling_target" "social_context_gsi_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/followed-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "social_context_gsi_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/followed-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "social_context_activity_gsi_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/activity-by-user-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "social_context_activity_gsi_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/activity-by-user-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

# ── Scaling policies: social-context table ──

resource "aws_appautoscaling_policy" "social_context_table_read" {
  name               = "social-context-table-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.social_context_table_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "social_context_table_write" {
  name               = "social-context-table-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.social_context_table_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

# ── Scaling policies: social-context GSI ──

resource "aws_appautoscaling_policy" "social_context_gsi_read" {
  name               = "social-context-gsi-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/followed-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.social_context_gsi_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "social_context_gsi_write" {
  name               = "social-context-gsi-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/followed-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.social_context_gsi_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "social_context_activity_gsi_read" {
  name               = "social-context-activity-gsi-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/activity-by-user-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.social_context_activity_gsi_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "social_context_activity_gsi_write" {
  name               = "social-context-activity-gsi-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.social_context.name}/index/activity-by-user-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.social_context_activity_gsi_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

# S3 Bucket for public profile avatars
resource "aws_s3_bucket" "avatars" {
  bucket = "social-context-avatars-${data.aws_caller_identity.current.account_id}-${terraform.workspace}"

  tags = {
    Name        = "social-context-avatars-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

resource "aws_s3_bucket_public_access_block" "avatars" {
  bucket = aws_s3_bucket.avatars.id

  block_public_acls       = false
  block_public_policy     = false
  ignore_public_acls      = false
  restrict_public_buckets = false
}

resource "aws_s3_bucket_ownership_controls" "avatars" {
  bucket = aws_s3_bucket.avatars.id

  rule {
    object_ownership = "BucketOwnerPreferred"
  }
}

resource "aws_s3_bucket_policy" "avatars_public_read" {
  bucket = aws_s3_bucket.avatars.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Sid       = "PublicReadAvatars"
        Effect    = "Allow"
        Principal = "*"
        Action    = "s3:GetObject"
        Resource  = "${aws_s3_bucket.avatars.arn}/avatars/*"
      }
    ]
  })

  depends_on = [aws_s3_bucket_public_access_block.avatars]
}

# IAM Role for Lambda execution
resource "aws_iam_role" "lambda_execution" {
  name = "social-context-lambda-execution-role-${terraform.workspace}"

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
  name        = "social-context-dynamodb-access-${terraform.workspace}"
  description = "DynamoDB access policy for social-context Lambda"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "dynamodb:GetItem",
          "dynamodb:PutItem",
          "dynamodb:Query",
          "dynamodb:Scan",
          "dynamodb:UpdateItem",
          "dynamodb:DeleteItem"
        ]
        Resource = [
          aws_dynamodb_table.social_context.arn,
          "${aws_dynamodb_table.social_context.arn}/index/*"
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

# IAM Policy for invoking UserTracking Lambda
resource "aws_iam_policy" "user_tracking_invoke" {
  name        = "social-context-user-tracking-invoke-${terraform.workspace}"
  description = "Policy for social-context Lambda to invoke UserTracking"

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

# IAM Policy for avatar object storage access
resource "aws_iam_policy" "avatar_storage_access" {
  name        = "social-context-avatar-storage-access-${terraform.workspace}"
  description = "S3 avatar storage access policy for social-context Lambda"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "s3:PutObject",
          "s3:PutObjectAcl",
          "s3:DeleteObject"
        ]
        Resource = "${aws_s3_bucket.avatars.arn}/avatars/*"
      }
    ]
  })
}

# Attach avatar storage policy to Lambda role
resource "aws_iam_role_policy_attachment" "avatar_storage_access" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = aws_iam_policy.avatar_storage_access.arn
}

# Attach basic Lambda execution policy (CloudWatch logs)
resource "aws_iam_role_policy_attachment" "lambda_basic_execution" {
  role       = aws_iam_role.lambda_execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

# CloudWatch Log Group for Lambda
resource "aws_cloudwatch_log_group" "social_context" {
  name              = "/aws/lambda/social-context-api-${terraform.workspace}"
  retention_in_days = 1
}

# Lambda Function
resource "aws_lambda_function" "social_context_api" {
  function_name    = "social-context-api-${terraform.workspace}"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 10
  memory_size      = 512
  filename         = "${path.module}/../bin/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/bootstrap.zip")

  environment {
    variables = {
      TABLE_NAME             = aws_dynamodb_table.social_context.name
      USER_TRACKING_URL      = data.terraform_remote_state.user_tracking.outputs.lambda_function_url
      SERIES_CATALOG_URL     = data.terraform_remote_state.series_catalog.outputs.lambda_function_url
      MOVIE_CATALOG_URL      = data.terraform_remote_state.movie_catalog.outputs.lambda_function_url
      COGNITO_USER_POOL_ID   = var.frontend_cognito_user_pool_id
      COGNITO_CLIENT_ID      = var.frontend_cognito_client_id
      AVATAR_BUCKET_NAME     = aws_s3_bucket.avatars.bucket
      AVATAR_PUBLIC_BASE_URL = "https://${aws_s3_bucket.avatars.bucket}.s3.${var.aws_region}.amazonaws.com"
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_iam_role_policy_attachment.avatar_storage_access,
    aws_cloudwatch_log_group.social_context
  ]

  tags = {
    Name        = "social-context-api-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

# Lambda Function URL with IAM authentication
resource "aws_lambda_function_url" "social_context" {
  function_name      = aws_lambda_function.social_context_api.function_name
  authorization_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_url" {
  statement_id           = "AllowBFFInvokeUrl"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.social_context_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_function" {
  statement_id  = "AllowBFFInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.social_context_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
}

resource "aws_lambda_permission" "user_tracking_function_url" {
  statement_id           = "AllowUserTrackingInvokeUrl"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.social_context_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/user-tracking-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "user_tracking_invoke_function" {
  statement_id  = "AllowUserTrackingInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.social_context_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/user-tracking-lambda-execution-role-${terraform.workspace}"
}
