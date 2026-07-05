---
id: T-008
title: CI環境でのverify再現性(terraformセットアップとE2E起動の堅牢化)
status: in_progress
labels: ci
created: 2026-07-05
---

## 受入基準

RED = 実CIの失敗ラン 28755722128系列(run 28755697069: FAIL=3)

- [ ] Given GitHub Actions ubuntu-latest When ci.yml が実行される
      Then terraform が利用可能で G4.1/G4.2 が PASS する
      (バージョンは scripts/tool-versions.env の TERRAFORM_VERSION に固定)
- [ ] Given CIの遅い環境 When run-e2e.sh がFE/BEを起動する
      Then 起動待ちが30秒まで許容され、起動失敗時はサーバログが出力される(診断可能性)
- [ ] Given 修正後のmain When pushする Then 実Actionsの ci ランが success で完了する
- [ ] ローカルの `make verify` も引き続き FAIL=0

## 文脈ポインタ

- 失敗ラン: `gh run view 28755697069 --log-failed`
- .github/workflows/ci.yml(setup-terraform追加箇所)
- scripts/run-e2e.sh(wait_for / プロセス起動)
- scripts/tool-versions.env(TERRAFORM_VERSION=1.15.7)
- CLAUDE.md ルール6(本チケットはゲート実行環境の修正であり、ゲート基準自体の変更はしない)

## スコープ外

- ゲート基準(quality-gates.md)の変更
- ブランチ保護の設定(プラン制約。人間の判断待ち)
- claude.yml の実行検証(ANTHROPIC_API_KEYシークレット未設定のため)
