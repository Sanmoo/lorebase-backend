output "lambda_function_url" {
  value = aws_lambda_function_url.recommendation.function_url
}

output "lambda_function_name" {
  value = aws_lambda_function.recommendation_api.function_name
}
