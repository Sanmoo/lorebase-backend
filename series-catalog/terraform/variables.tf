variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "tmdb_api_key" {
  description = "TMDB API Key"
  type        = string
  sensitive   = true
}
