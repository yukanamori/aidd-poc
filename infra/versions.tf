terraform {
  required_version = ">= 1.9"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }

  # 本番運用ではS3+DynamoDBのリモートバックエンドを使う(docs/deployment.md)。
  # PoCでは静的検証のみのためローカルバックエンド。
}

provider "aws" {
  region = var.region
}
