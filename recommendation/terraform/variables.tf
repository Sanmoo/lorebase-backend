variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "frontend_cognito_user_pool_id" {
  description = "Cognito User Pool ID for JWT validation"
  type        = string
  sensitive   = true
}

variable "frontend_cognito_client_id" {
  description = "Cognito App Client ID for JWT validation"
  type        = string
  sensitive   = true
}


variable "tf_state_bucket" {
  description = "S3 bucket holding the Terraform remote state (read via terraform_remote_state)"
  type        = string
}
