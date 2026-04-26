variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "series_catalog_url" {
  description = "URL for series-catalog Lambda function"
  type        = string
}

variable "user_tracking_url" {
  description = "URL for user-tracking Lambda function"
  type        = string
}

variable "recommendation_url" {
  description = "URL for recommendation Lambda function"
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
