variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "series_catalog_function_name" {
  description = "Lambda function name for the series-catalog service"
  type        = string
}
