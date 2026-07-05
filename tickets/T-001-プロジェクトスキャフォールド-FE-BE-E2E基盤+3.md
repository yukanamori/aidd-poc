---
id: T-001
title: プロジェクトスキャフォールド(FE/BE/E2E基盤+3列ボード表示)
status: in_progress
labels: scaffold
created: 2026-07-05
---

## 受入基準

E2E(クリティカルパス):

- [ ] Given アプリが起動している When ルートページを開く
      Then 見出し「Kanban」と3つの列「Todo」「Doing」「Done」が表示される

単体・API:

- [ ] Given バックエンドが起動している When `GET /api/healthz` を呼ぶ
      Then 200 と `{"status":"ok"}` が返る
- [ ] Given 空のリポジトリ When `GET /api/tasks` Then 200 と `{"tasks":[]}` が返る

機械検証(ゲートの活性化):

- [ ] `make verify` で G1(FE)・G2(BE)・G3(E2E)の各ゲートが SKIP ではなく PASS になる

## 文脈ポインタ

- ADR-0007(ヘキサゴナル構造: internal/domain|app|port|adapter、cmd/server)
- ADR-0004 / docs/quality-gates.md(G1: tsc/eslint/prettier/vitest80%/build/audit、
  G2: gofmt/vet/staticcheck/gosec/test/coverage80%/govulncheck/build)
- CLAUDE.md(FEのAPI呼び出しは src/api/ のみ)
- 未作成の補助スクリプト: scripts/run-e2e.sh(G3.1)・scripts/go-coverage.sh(G2.6)も本チケットで作る

## スコープ外

- タスクの作成・遷移・削除・WIP制限(T-002〜T-005)
- DynamoDBアダプタ・IaC(T-006以降)
- 見た目の作り込み(最小限のCSSのみ)
