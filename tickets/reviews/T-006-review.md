# レビュー記録: T-006 AWS IaC(Terraform)とデプロイ手順書

- 日付: 2026-07-05
- レビュアー: reviewer(claude-fable-5、ADR-0008)
- 実装者: architect(claude-fable-5=本セッション。IaC設計はADR-0008のarchitect区分)

## 判定: 承認

## テスト改変の有無

- なし。本チケットの「RED→GREEN」は G4.1/G4.2 の SKIP→PASS が相当
  (宣言的IaCに単体テストの概念がないため。この解釈は振り返りに記載)

## 検査結果

1. **受入基準との突合**: G4.1/G4.2 PASS(SKIP解消、全ゲートSKIP=0)。
   ADR-0007の構成要素(S3+CloudFront OAC / API GW HTTP API / Lambda arm64 /
   DynamoDB)がすべて定義され、`terraform validate` 成功
2. **セキュリティ**: S3は全public block+OAC経由のみ。IAMはテーブル単位の
   最小権限(Scan/CRUD5アクション)。CloudFrontはredirect-to-https/https-only
3. **検証可能性への配慮**: lambda.zip未生成でもvalidateが通るようfileexistsガード
4. **一貫性**: 同一オリジン設計(/api/*ルーティング)によりFEコードが
   ローカルと本番で無差分 — vite proxyの設計(T-001)と整合
5. **申し送りの反映**: T-004レビューのTOCTOU制約が dynamodb.tf コメントと
   deployment.md の両方に記載されている

## 指摘(非ブロッキング)

- CloudFrontのマネージドポリシーIDがハードコード(データソース
  aws_cloudfront_cache_policy での参照が望ましいが、validateのみのPoCでは許容)
- tfsec/checkov等のIaC SASTは未導入 → 自己修正ラウンドの検討事項
