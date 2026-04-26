variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "frontend_cognito_user_pool_id" {
  description = "Cognito User Pool ID from the Amplify frontend"
  type        = string
}

variable "frontend_cognito_client_id" {
  description = "Cognito App Client ID from the Amplify frontend"
  type        = string
}
