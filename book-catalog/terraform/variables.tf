variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "us-east-1"
}

variable "google_books_api_key" {
  description = "Google Books API key"
  type        = string
  sensitive   = true
}
