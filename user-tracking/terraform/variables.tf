variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "series_catalog_url" {
  description = "URL for the series-catalog service"
  type        = string
}
