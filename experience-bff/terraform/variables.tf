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

variable "cognito_callback_urls" {
  description = "List of allowed callback URLs for Cognito"
  type        = list(string)
  default     = ["http://localhost:3000/callback"]
}

variable "cognito_logout_urls" {
  description = "List of allowed logout URLs for Cognito"
  type        = list(string)
  default     = ["http://localhost:3000/"]
}
