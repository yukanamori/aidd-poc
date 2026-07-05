output "cloudfront_domain" {
  description = "アプリの公開URL(https://)"
  value       = aws_cloudfront_distribution.frontend.domain_name
}

output "frontend_bucket" {
  description = "FE成果物のアップロード先バケット"
  value       = aws_s3_bucket.frontend.id
}

output "api_endpoint" {
  description = "API Gateway直エンドポイント(動作確認用)"
  value       = aws_apigatewayv2_api.http.api_endpoint
}

output "tasks_table" {
  description = "DynamoDBテーブル名(Lambda環境変数 TASKS_TABLE と一致)"
  value       = aws_dynamodb_table.tasks.name
}
