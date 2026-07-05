# AWSデプロイ手順(実行はしない)

本PoCでは課金回避の制約(ADR-0003)により **実デプロイは行わない**。
IaCは `terraform fmt -check` / `terraform validate`(品質ゲートG4)まで検証済み。
本書は認証情報と課金許可が得られた環境でそのまま実行できる手順を記す。

## 構成(ADR-0007)

```mermaid
flowchart LR
    U[ブラウザ] --> CF[CloudFront]
    CF -- "/*" --> S3[S3: FE静的ファイル<br/>非公開+OAC]
    CF -- "/api/*" --> APIGW[API Gateway<br/>HTTP API]
    APIGW --> L[Lambda: Go arm64<br/>provided.al2023]
    L --> DDB[(DynamoDB: tasks)]
```

同一オリジン(CloudFront)配下に `/` と `/api/*` を同居させるため、
FEコードはローカル開発(vite proxy)と本番で差分ゼロ。

## 前提

- AWS認証情報(`AWS_PROFILE` 等)と対象アカウントの課金許可
- Terraform >= 1.9 / Go 1.26+ / zip

## 手順

1. **Lambdaパッケージのビルド**
   ```bash
   bash scripts/build-lambda.sh   # backend/dist/lambda.zip を生成
   ```
2. **インフラ作成**
   ```bash
   cd infra
   terraform init            # 本番はS3バックエンドを versions.tf に設定してから
   terraform plan -out=tfplan
   terraform apply tfplan
   ```
3. **フロントエンドのビルドとアップロード**
   ```bash
   cd frontend && npm ci && npx vite build
   aws s3 sync dist "s3://$(terraform -chdir=../infra output -raw frontend_bucket)" --delete
   ```
4. **動作確認**
   ```bash
   CF=$(terraform -chdir=infra output -raw cloudfront_domain)
   curl -sf "https://$CF/api/healthz"   # {"status":"ok"}
   ```
5. **破棄(課金停止)**
   ```bash
   aws s3 rm "s3://<frontend_bucket>" --recursive && terraform -chdir=infra destroy
   ```

## 運用上の既知の制約・将来課題

- **WIP制限の非アトミック性(T-004レビュー)**: 現行アプリ層は「カウント→更新」の
  2段階でWIP制限を判定するため、並行アクセスで制限を突き抜けうる。マルチユーザ運用
  では DynamoDB の `TransactWriteItems` + 集約カウント項目(または status への
  条件式)による条件付き書き込みへ移行すること
- Lambdaのコールドスタート: Goは軽量だが、必要なら Provisioned Concurrency
- 未対応(PoCスコープ外): カスタムドメイン/ACM証明書、WAF、CloudWatchアラーム、
  マルチ環境(dev/prod)のワークスペース分割、コンテナイメージスキャン
- CloudFront キャッシュ: FE更新時は `aws cloudfront create-invalidation --paths '/*'`
