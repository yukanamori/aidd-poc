---
description: チケットに着手する(ブランチ作成→受入テスト固定(RED)→実装委譲)
---

チケット $ARGUMENTS に着手せよ。ワークフロー(docs/workflow-strategy.md §3)に従う:

1. `bash scripts/ticket.sh start $ARGUMENTS`(ブランチ feat/$ARGUMENTS 作成)
2. **test-author** の規約(.claude/agents/test-author.md)に従い、チケットの
   受入基準をE2E(クリティカルパスのみ)+単体テストに固定し、REDを確認する
3. **implementer** サブエージェント(claude-sonnet系。ADR-0008)に実装を委譲する。
   依頼文には「チケットID・テスト改変禁止・make verifyをgreen化」を必ず含める
4. green後 `bash scripts/ticket.sh review $ARGUMENTS` でレビューへ回す
