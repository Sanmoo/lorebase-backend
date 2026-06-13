variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "twitch_client_id" {
  description = "Twitch App Client ID used for IGDB API authentication"
  type        = string
}

variable "twitch_client_secret" {
  description = "Twitch App Client Secret used for IGDB API authentication"
  type        = string
  sensitive   = true
}

variable "frontend_cognito_user_pool_id" {
  description = "Cognito User Pool ID from the Amplify frontend"
  type        = string
  default     = ""
}

variable "frontend_cognito_client_id" {
  description = "Cognito App Client ID from the Amplify frontend"
  type        = string
  default     = ""
}
