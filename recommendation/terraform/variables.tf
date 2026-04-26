variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "user_tracking_function_name" {
  description = "Lambda function name for the user-tracking service"
  type        = string
}
