output "lambda_function_url" {
  value = aws_lambda_function_url.book_catalog.function_url
}

output "lambda_function_name" {
  value = aws_lambda_function.book_catalog_api.function_name
}

output "table_name" {
  value = aws_dynamodb_table.book_catalog.name
}
