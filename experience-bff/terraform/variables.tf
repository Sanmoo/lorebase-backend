variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "series_catalog_function_name" {
  description = "Lambda function name for series-catalog"
  type        = string
}

variable "user_tracking_function_name" {
  description = "Lambda function name for user-tracking"
  type        = string
}

variable "recommendation_function_name" {
  description = "Lambda function name for recommendation"
  type        = string
}

variable "cors_allowed_origins" {
  description = "List of allowed CORS origins"
  type        = list(string)
  default     = ["*"]
}

variable "frontend_cognito_user_pool_id" {
  description = "Cognito User Pool ID from the Amplify frontend"
  type        = string
}

variable "frontend_cognito_client_id" {
  description = "Cognito App Client ID from the Amplify frontend"
  type        = string
}
