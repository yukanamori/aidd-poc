# レビュー記録: T-004 Doing列のWIP制限

- 日付: 2026-07-05
- レビュアー: reviewer(claude-fable-5、ADR-0008)
- 実装者: implementer(claude-sonnet サブエージェント)

## 判定: 承認

## テスト改変の有無

- なし(git diffで確認)。FEは既存エラー機構の流用で変更ゼロ(スコープ最小の良い判断)

## 検査結果

1. **受入基準との突合**: 境界値(2→3成功、3で4件目拒否)、流出非制限、
   422 wip_limit、E2E(Todoに留まる+alert)— 完全一致
2. **層構造**: 制限値・判定ともdomain(`ValidateWIPLimit`)。app層はカウント供給のみ。
   handlerはエラーマッピングのみ。規約どおり
3. **失敗時不変**: Update前にreturn。テストで確認済み

## 既知の制約(承認済み・記録)

- **カウント→更新の非アトミック(TOCTOU)**: 並行する2つのMoveTaskが同時に
  count=2 を観測すると Doing が4件になりうる。PoCは単一ユーザ・単一プロセス
  (メモリアダプタ)前提で許容。DynamoDBアダプタ実装時は条件付き書き込み
  (TransactWriteItems + カウント維持 or status GSIでの条件式)を必須とする。
  → docs/deployment.md および振り返りに記載すること
