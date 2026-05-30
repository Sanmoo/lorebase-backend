output "lambda_function_url" {
  value = aws_lambda_function_url.social_context.function_url
}

output "lambda_function_arn" {
  value = aws_lambda_function.social_context_api.arn
}

output "avatar_bucket_name" {
  value = aws_s3_bucket.avatars.bucket
}
