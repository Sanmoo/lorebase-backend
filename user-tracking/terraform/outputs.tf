output "lambda_function_url" {
  value = aws_lambda_function_url.user_tracking.function_url
}

output "lambda_function_name" {
  value = aws_lambda_function.user_tracking_api.function_name
}

output "table_name" {
  value = aws_dynamodb_table.user_tracking.name
}
