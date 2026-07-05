---
id: T-009
title: vite previewのIPv6バインドでE2EがCIで失敗する(T-008残)
status: in_progress
labels: ci
created: 2026-07-05
---

## 受入基準

RED = 実CI run 28755954259(G3.1のみFAIL。vite previewは起動するが
`localhost`が::1にのみバインドされ 127.0.0.1 へのcurlが失敗)

- [ ] Given CIランナー(localhost→::1解決)When run-e2e.sh がFEを起動する
      Then vite preview が 127.0.0.1 に明示バインドされ、ヘルスチェックが通る
- [ ] Given 修正後のmain When push Then 実Actionsの ci ランが **success**
- [ ] ローカル `make verify` FAIL=0 を維持

## 文脈ポインタ

- 失敗ラン: `gh run view 28755954259 --log`(G3.1ブロックにvite起動ログあり)
- scripts/run-e2e.sh(`npx vite preview --port $FE_PORT`)
- T-008(前段の修正。診断ログ出力のおかげで本原因が特定できた)

## スコープ外

- E2Eテスト内容・ゲート基準の変更
- playwright.config.ts の baseURL 方式変更(環境変数E2E_BASE_URLは既存のまま)
