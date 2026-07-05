variable "region" {
  description = "AWSリージョン"
  type        = string
  default     = "ap-northeast-1"
}

variable "app_name" {
  description = "リソース名のプレフィックス"
  type        = string
  default     = "aidd-kanban"
}

variable "lambda_zip_path" {
  description = "Lambdaデプロイパッケージ(bootstrapを含むzip)のパス。scripts/build-lambda.sh が生成する"
  type        = string
  default     = "../backend/dist/lambda.zip"
}
