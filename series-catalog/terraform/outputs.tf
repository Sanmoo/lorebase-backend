output "lambda_function_url" {
  value = aws_lambda_function_url.series_catalog.function_url
}

output "lambda_function_name" {
  value = aws_lambda_function.series_catalog_api.function_name
}
