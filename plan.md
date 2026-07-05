# plan.md — AI駆動開発ワークフロー戦略 PoC 計画

> このファイルは常に「次に何をするか」を示す。イテレーション毎に更新する。
> 進捗の事実記録は progress.md、設計判断は docs/adr/ に置く。

## ミッション要約

AI駆動開発(AIDD)の開発ワークフロー戦略を設計し、題材アプリのPoCで検証し、
自己修正を経て完成させる。人間は介在しない。

- 対象: Webアプリ。FE: React + Vite + TypeScript / BE: Go / クラウド: AWS(IaCのみ、実デプロイなし)
- 成果物: ①戦略説明資料(Markdown+Mermaid) ②ADR一式 ③動作するPoC+CI+チケット駆動パイプライン ④振り返りレポート

## 環境制約(2026-07-05 確認、詳細は progress.md)

- `gh` CLI **未認証**(ミッション前提と相違)・Docker **無し**(LocalStack不可)
- → GitHub側パイプラインは「設計+静的検証」まで。実行はローカル・シミュレーションで代替(ADR-0003)
- ネットワークは開通(npm / Go proxy / 外部API取得可)。Go 1.26 / Node 22 / Terraform あり

## 終了条件(ミッション指定)

1. フェーズ0の品質ゲートをCI(ローカルゲート `make verify` + GitHub Actions定義)がグリーンで通過
2. 説明資料・ADR・振り返りレポートが揃い、実装と矛盾しない
3. チケット→ブランチ→PR→CI→マージの証跡がリポジトリに残る

## イテレーション計画

各イテレーションは「計画→実行→機械検証→振り返り→計画更新」で回し、完了時にコミットする。
DoD = Definition of Done(機械検証可能な完了条件)。

| # | 内容 | DoD(機械検証) | 状態 |
|---|------|----------------|------|
| 0 | ブートストラップ(plan/progress/ADR基盤、環境制約の記録) | `plan.md` `progress.md` `docs/adr/0001` `0002` `0003` が存在し `git log` にコミットがある | **完了** (8de89c8) |
| 1 | フェーズ0: 品質基準の定義とゲート実装 | `make verify` が exit 0 / `docs/quality-gates.md` の全項目が verify スクリプト内にコマンドとして存在(grep照合) | **完了** (543acbd) |
| 2 | ワークフロー戦略 v1 説明資料 + 主要ADR(題材選定、モデル割当、パイプライン設計、ナレッジ反証) | 資料内Mermaidがパーサでシンタックス検証を通る(G5.5) / ADR 4本以上 / `make verify` green | **完了** |
| 3 | ハーネス実装(CLAUDE.md, hooks, カスタムコマンド, サブエージェント定義, チケットスクリプト) | hooks がテスト入力で期待動作(スクリプトの自動テスト)/ `make verify` green | 未着手 |
| 4 | PoCスキャフォールド(FE/BE/E2E基盤/CI本配線) | FE build+test / BE build+test / E2E スモーク1本 green / `make verify` green | 未着手 |
| 5+ | チケット駆動で機能開発(設計したワークフロー自身を使用)× 複数チケット | 各チケット: BDD受入基準→E2E/単体→実装→PRシミュレーション→CI green→マージ履歴 | 未着手 |
| 6 | IaC(Terraform)+ 静的検証 + デプロイ手順書 | `terraform fmt -check` + `terraform validate` green(verifyに組込) | 未着手 |
| 7 | 自己修正ラウンド(PoCで見つけた欠陥のワークフローへの反映、品質基準の見直し) | 修正がADR/資料に反映され `make verify` green / 資料と実装の突合チェックスクリプト green | 未着手 |
| 8 | 振り返りレポート + 最終整合性チェック | `retrospective.md` 存在 / 終了条件チェックスクリプト `scripts/check-done.sh` が exit 0 | 未着手 |

## 現在のイテレーション: 3(ハーネス実装)

- [ ] CLAUDE.md(規約・ゲート・チケット手順)
- [ ] .claude/hooks(PreToolUse: main保護/force push遮断、PostToolUse: 自動整形)+ hooksの自動テスト
- [ ] .claude/agents(planner/test-author/implementer/reviewer、ADR-0008準拠)
- [ ] .claude/commands(/ticket-start /pr-simulate /new-ticket)
- [ ] scripts/ticket.sh(起票・遷移)、scripts/pr.sh(PRシミュレーション+マージ)
- [ ] .github/workflows(ci.yml / claude.yml)→ G5.3 actionlint
- [ ] tickets/ 形式チェッカー scripts/check-tickets.sh(G5.4)
