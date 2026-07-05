# レビュー記録: T-005 タスク削除

- 日付: 2026-07-05
- レビュアー: reviewer(claude-fable-5、ADR-0008)
- 実装者: implementer(claude-sonnet サブエージェント)

## 判定: 承認

## テスト改変の有無

- なし(git diffで確認)

## 検査結果

1. **受入基準との突合**: 204(空ボディ)/404/一覧からの消滅/全列×ボタン/E2E — 一致
2. **204対応**: 既存request()を触らずrequestNoContent()を新設。既存動作を壊さない
   保守的で正しい判断
3. **層構造**: port.ErrNotFound → app.ErrTaskNotFound 変換の既存パターンを踏襲

## 指摘(記録)

- `Board.onDelete` が省略可能(`?`)なのは、test-author(T-003)が固定した
  Board.move.test.tsx が onDelete を渡していないことへの適応。実装者の判断は
  制約下で最善。**教訓(test-author側)**: コンポーネントのprops契約を跨ぎ
  チケットで固定するときは、後続チケットでの拡張を見越して `ComponentProps` 型の
  部分適用やヘルパーを用意すべきだった → 振り返りに記載
