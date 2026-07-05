# progress.md — 進捗・事実記録

> 事実(何をした・何が起きた・何に詰まった・どう回避した)を時系列で記録する。
> 判断の理由は docs/adr/、次の行動は plan.md を参照。

## 2026-07-05

### イテレーション0: ブートストラップ

**環境調査の結果:**

| 項目 | 結果 |
|------|------|
| リポジトリ | `/workspaces/aidd-docs`(git初期化済・コミット0件・remoteなし) |
| gh CLI | **未認証**。`gh auth status` → not logged in、`GH_TOKEN` も無し。ミッション前提(認証済)と相違 |
| Docker | **無し**。LocalStack・act(Actionsローカル実行)は不可 |
| ネットワーク | 開通。registry.npmjs.org / proxy.golang.org / api.github.com(匿名)いずれも 200 |
| ツール | Go 1.26.4 / Node 22.23.1 / npm 10.9.8 / Terraform あり |

**詰まり①: gh未認証**
- 試した代替案: `GH_TOKEN` 環境変数の探索(無し)、`~/.config/gh/hosts.yml`(無し)
- 次善策: GitHub側の構成(Issues/Actions/ブランチ保護)は完全に設計・実装(YAML)し、
  actionlint等で静的検証。実行系はローカルのチケット駆動シミュレーション
  (tickets/ ディレクトリ + PRシミュレーションスクリプト + `--no-ff` マージ履歴)で
  「チケット→ブランチ→PR→CI→マージ」の証跡をgit履歴に残す。→ ADR-0003
- 各イテレーション開始時に `gh auth status` を再確認し、認証が回復したら実GitHubへ移行する

**詰まり②: Docker無し**
- 影響: LocalStackによるAWS模擬が不可
- 次善策: ミッションが許容する「IaCの静的検証(validate/plan)までに留める」を採用。
  Terraformは fmt/validate を品質ゲートに組込み。実デプロイ手順はドキュメント化 → ADR-0003に併記

**実施:**
- plan.md / progress.md / ADR基盤(0001: ADR採用, 0002: リポジトリ戦略, 0003: 環境制約への対応)を作成
