output "lambda_function_url" {
  value = aws_lambda_function_url.movie_catalog.function_url
}

output "lambda_function_name" {
  value = aws_lambda_function.movie_catalog_api.function_name
}

output "table_name" {
  value = aws_dynamodb_table.movie_catalog.name
}
