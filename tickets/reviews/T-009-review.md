# レビュー記録: T-009 vite previewのIPv6バインド問題

- 日付: 2026-07-06
- レビュアー: reviewer(claude-fable-5、ADR-0008)
- 実装者: architect(claude-fable-5=本セッション)

## 判定: 承認

## テスト改変の有無

- なし(run-e2e.sh の起動オプション1行のみ)

## 検査結果

1. 根本原因が特定されている(T-008で追加した診断ログが機能し、
   「起動していない」から「起動しているが127.0.0.1に届かない」へ切り分けできた)
2. 修正は最小(--host 127.0.0.1 の明示)。curl/Playwright側と整合
3. ローカル: E2E 6本PASS、make verify FAIL=0
4. 実CIのsuccessはマージ後push で確認し、progress.md に記録する
   (T-008で同基準を未達のままクローズした反省から、今回は確認完了までを
   progress.md 追記の条件とする)
