---
id: T-010
title: LocalStackによるDynamoDBアダプタ統合テストとterraform plan検証
status: in_progress
labels: infra
created: 2026-07-05
---

## 前提(ブロッカー)

- Docker が利用可能であること(devcontainer に docker-in-docker featureを追加済み。
  **コンテナのリビルドが必要** — 人間の操作待ち)
- 着手時に `docker info` が成功することを確認してから start すること

## 受入基準

統合テスト(実LocalStack、実AWSは呼ばない):

- [ ] Given LocalStackのDynamoDB When 統合テスト(ビルドタグ `integration` 等で
      単体と分離)を実行する Then dynamodbアダプタの List/Get/Create/Update/Delete が
      実DynamoDB API相手にfake検証(T-007)と同じ契約を満たす
- [ ] Given 条件付き書き込み When 既存IDへCreate/未存在IDへUpdate Then
      実DynamoDBの ConditionalCheckFailedException 経由で port.ErrNotFound 等に
      変換される(fakeの模擬が実挙動と一致することの確認)

IaC:

- [ ] Given LocalStackエンドポイント設定 When `terraform plan` Then エラーなく
      計画が生成される(validateより深い検証。applyはしない)

ゲート:

- [ ] 統合テストはローカル専用ターゲット(例: `make verify-integration`)とし、
      既存の `make verify`(CI)には含めない(CIランナーにLocalStackが無いため。
      含める場合はci.ymlへのservices追加を別チケットで)
- [ ] `make verify` は引き続き FAIL=0

## 文脈ポインタ

- T-007(fake検証とnarrow interface)/ tickets/reviews/T-004-review.md(TOCTOU)
- infra/(terraform構成)/ scripts/tool-versions.env
- LocalStackはdocker runで起動(docker compose導入は任意)

## スコープ外

- 実AWSへの接続・課金リソース作成(引き続き禁止)
- WIP制限のTransactWriteItems化(検出された場合は別チケット起票)
- CIへのLocalStack組み込み
