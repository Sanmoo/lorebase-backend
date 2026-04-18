variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "user_tracking_url" {
  description = "URL for the user-tracking service"
  type        = string
}
