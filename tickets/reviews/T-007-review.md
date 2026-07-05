# レビュー記録: T-007 DynamoDBアダプタとLambdaエントリポイント

- 日付: 2026-07-05
- レビュアー: reviewer(claude-fable-5、ADR-0008)
- 実装者: implementer(claude-sonnet サブエージェント)

## 判定: 承認

## テスト改変の有無

- なし(git diffで確認)

## 検査結果

1. **受入基準との突合**: 往復変換(VO保持・time.Equal)、port.ErrNotFound変換
   (ConditionalCheckFailedException/空Item)、不正itemの非隠蔽 — 固定テスト通りGREEN
2. **ポート&アダプター(ADR-0005/0007の核心検証)**: 既存の httpapi/app/domain を
   **一切変更せず**に永続化実装を追加できた。インターフェース設計による文脈分離が
   実際に機能した証跡
3. **narrow interface**: *dynamodb.Client がそのまま満たす4メソッドのみ切り出し。
   fakeテストと本番クライアントの互換が型で保証される
4. **安全性**: Createにattribute_not_exists(上書き防止)、Update/Deleteに
   attribute_exists。gosec/govulncheck とも新規AWS依存で検出0(抑制なし)
5. **Lambda**: TASKS_TABLE未設定で即時Fatal(設定ミスの早期検知)。
   infra/api.tf の環境変数名と一致

## 指摘(記録)

- WIP制限のTOCTOUはこのアダプタでも未解決(既知の制約。deployment.md記載済み)。
  アプリ層カウント方式のままではDynamoDBでも競合しうる
