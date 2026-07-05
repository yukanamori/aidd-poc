---
id: T-007
title: DynamoDBアダプタとLambdaエントリポイント
status: in_progress
labels: infra
created: 2026-07-05
---

## 受入基準

単体(DynamoDBアダプタ。実AWSは呼ばない=narrow interfaceのfakeで検証):

- [ ] Given fakeのDynamoDBクライアント When List/Get/Create/Update/Delete を呼ぶ
      Then port.TaskRepository契約(見つからない場合port.ErrNotFound含む)を満たす
- [ ] Given DynamoDBのAttributeValue表現 When Taskへ変換する Then
      TaskTitle等のvalue objectが保たれる(往復変換テスト)

ビルド:

- [ ] Given cmd/lambda When `go build ./...` Then API Gatewayプロキシ統合の
      Lambdaハンドラ(既存のhttpapi.NewHandlerを再利用)がビルドできる
- [ ] `make verify` 全ゲートgreen(G2.6のコアカバレッジはdomain/app対象のまま)

## 文脈ポインタ

- ADR-0007(ポート&アダプター。アダプタ差し替えがこのチケットの目的)
- backend/internal/port/repository.go(満たすべきポート契約)
- backend/internal/adapter/memory/(参照実装とテストの形)
- tickets/reviews/T-004-review.md(条件付き書き込み要件 → 実装コメントに明記)

## スコープ外

- 実AWSへの接続・統合テスト(LocalStack不可のため。fake検証まで)
- インフラ定義(T-006)
- memoryアダプタからの移行スクリプト
