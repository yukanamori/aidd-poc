---
id: T-006
title: AWS IaC(Terraform)とデプロイ手順書
status: in_progress
labels: infra
created: 2026-07-05
---

## 受入基準

機械検証(IaC静的検証。実リソースは作成しない=ミッション制約):

- [ ] Given infra/ が存在する When `make verify` Then G4.1(fmt)・G4.2(validate)が
      SKIPではなくPASSになる
- [ ] Given Terraform構成 When `terraform validate` Then ADR-0007の構成要素
      (S3+CloudFront / API Gateway HTTP API / Lambda / DynamoDBテーブル)が定義されている

ドキュメント:

- [ ] Given docs/deployment.md When 読む Then 実デプロイ手順(terraform plan/apply、
      Lambdaバイナリのビルド、FEアップロード)と、実行しない理由(課金制約)、
      T-004レビューで記録したDynamoDBの条件付き書き込み要件が記載されている

## 文脈ポインタ

- ADR-0003(実リソース作成禁止・静的検証まで)/ ADR-0007(サーバレス構成の選定理由)
- tickets/reviews/T-004-review.md(WIP制限のTOCTOU→DynamoDB条件付き書き込み要件)
- scripts/verify.sh の G4.1/G4.2(terraform -chdir=infra を想定)

## スコープ外

- 実際の terraform apply / AWSリソース作成(禁止)
- DynamoDBアダプタのGo実装・Lambdaハンドラ(T-007)
- カスタムドメイン・TLS証明書・WAF(手順書に将来課題として記載のみ)
