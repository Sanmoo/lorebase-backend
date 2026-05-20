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
    key          = "series-catalog/terraform.tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = true
  }
}

provider "aws" {
  region = var.aws_region
}

data "aws_caller_identity" "current" {}

# DynamoDB Table for Series Catalog
resource "aws_dynamodb_table" "series_catalog" {
  name           = "series-catalog-${terraform.workspace}"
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

  # GSI1: Genre index - for querying series by genre
  global_secondary_index {
    name            = "genre-index"
    hash_key        = "GSI1PK"
    range_key       = "GSI1SK"
    projection_type = "ALL"
    read_capacity   = 1
    write_capacity  = 1
  }

  # GSI2: Title prefix index - for searching series by title
  global_secondary_index {
    name            = "title-index"
    hash_key        = "GSI2PK"
    range_key       = "GSI2SK"
    projection_type = "ALL"
    read_capacity   = 1
    write_capacity  = 1
  }

  tags = {
    Name        = "series-catalog"
    Environment = terraform.workspace
    Project     = "lorebase"
  }

  # Application Auto Scaling owns provisioned throughput after creation.
  lifecycle {
    ignore_changes = [
      read_capacity,
      write_capacity,
      global_secondary_index,
    ]
  }
}

# ── Auto Scaling: series-catalog table ──

resource "aws_appautoscaling_target" "series_catalog_table_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "series_catalog_table_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

# ── Auto Scaling: series-catalog GSIs ──

resource "aws_appautoscaling_target" "series_catalog_gsi1_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/genre-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "series_catalog_gsi1_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/genre-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "series_catalog_gsi2_read" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/title-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

resource "aws_appautoscaling_target" "series_catalog_gsi2_write" {
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/title-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  min_capacity       = 1
  max_capacity       = 5
}

# ── Scaling policies: series-catalog table ──

resource "aws_appautoscaling_policy" "series_catalog_table_read" {
  name               = "series-catalog-table-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}"
  scalable_dimension = "dynamodb:table:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.series_catalog_table_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "series_catalog_table_write" {
  name               = "series-catalog-table-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}"
  scalable_dimension = "dynamodb:table:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.series_catalog_table_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

# ── Scaling policies: series-catalog GSIs ──

resource "aws_appautoscaling_policy" "series_catalog_gsi1_read" {
  name               = "series-catalog-gsi1-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/genre-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.series_catalog_gsi1_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "series_catalog_gsi1_write" {
  name               = "series-catalog-gsi1-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/genre-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.series_catalog_gsi1_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "series_catalog_gsi2_read" {
  name               = "series-catalog-gsi2-read-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/title-index"
  scalable_dimension = "dynamodb:index:ReadCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.series_catalog_gsi2_read]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBReadCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

resource "aws_appautoscaling_policy" "series_catalog_gsi2_write" {
  name               = "series-catalog-gsi2-write-autoscaling"
  service_namespace  = "dynamodb"
  resource_id        = "table/${aws_dynamodb_table.series_catalog.name}/index/title-index"
  scalable_dimension = "dynamodb:index:WriteCapacityUnits"
  policy_type        = "TargetTrackingScaling"
  depends_on         = [aws_appautoscaling_target.series_catalog_gsi2_write]

  target_tracking_scaling_policy_configuration {
    predefined_metric_specification {
      predefined_metric_type = "DynamoDBWriteCapacityUtilization"
    }
    target_value       = 70
    scale_in_cooldown  = 60
    scale_out_cooldown = 60
  }
}

# IAM Role for Lambda execution
resource "aws_iam_role" "lambda_execution" {
  name = "series-catalog-lambda-execution-role-${terraform.workspace}"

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
  name        = "series-catalog-dynamodb-access-${terraform.workspace}"
  description = "DynamoDB access policy for series-catalog Lambda"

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
          aws_dynamodb_table.series_catalog.arn,
          "${aws_dynamodb_table.series_catalog.arn}/index/*"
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
resource "aws_cloudwatch_log_group" "series_catalog" {
  name              = "/aws/lambda/series-catalog-api-${terraform.workspace}"
  retention_in_days = 14
}

# Lambda Function
resource "aws_lambda_function" "series_catalog_api" {
  function_name    = "series-catalog-api-${terraform.workspace}"
  role             = aws_iam_role.lambda_execution.arn
  handler          = "bootstrap"
  runtime          = "provided.al2"
  timeout          = 10
  memory_size      = 512
  filename         = "${path.module}/../bin/bootstrap.zip"
  source_code_hash = filebase64sha256("${path.module}/../bin/bootstrap.zip")

  environment {
    variables = {
      TABLE_NAME   = aws_dynamodb_table.series_catalog.name
      TMDB_API_KEY = var.tmdb_api_key
    }
  }

  depends_on = [
    aws_iam_role_policy_attachment.lambda_basic_execution,
    aws_cloudwatch_log_group.series_catalog
  ]

  tags = {
    Name        = "series-catalog-api-${terraform.workspace}"
    Environment = terraform.workspace
    Project     = "lorebase"
  }
}

# Lambda Function URL with IAM authentication
resource "aws_lambda_function_url" "series_catalog" {
  function_name      = aws_lambda_function.series_catalog_api.function_name
  authorization_type = "AWS_IAM"
}

# Allow experience-bff Lambda to invoke this Function URL via IAM auth
resource "aws_lambda_permission" "function_url" {
  statement_id           = "AllowBFFInvoke"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.series_catalog_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "function_url_invoke_function" {
  statement_id  = "AllowBFFInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.series_catalog_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/experience-bff-lambda-execution-role-${terraform.workspace}"
}

# Allow user-tracking Lambda to invoke this Function URL via IAM auth
resource "aws_lambda_permission" "user_tracking_function_url" {
  statement_id           = "AllowUserTrackingInvokeUrl"
  action                 = "lambda:InvokeFunctionUrl"
  function_name          = aws_lambda_function.series_catalog_api.function_name
  principal              = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/user-tracking-lambda-execution-role-${terraform.workspace}"
  function_url_auth_type = "AWS_IAM"
}

resource "aws_lambda_permission" "user_tracking_invoke_function" {
  statement_id  = "AllowUserTrackingInvokeFunction"
  action        = "lambda:InvokeFunction"
  function_name = aws_lambda_function.series_catalog_api.function_name
  principal     = "arn:aws:iam::${data.aws_caller_identity.current.account_id}:role/user-tracking-lambda-execution-role-${terraform.workspace}"
}
