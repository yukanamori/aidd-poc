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
- イテレーション0完了コミット: `8de89c8`

### イテレーション1: フェーズ0(品質基準の定義とゲート実装)

**実施:**
- `docs/quality-gates.md`(G1〜G6、24ゲート)、`scripts/verify.sh`、`scripts/check-consistency.sh`、
  `scripts/install-tools.sh`、`scripts/tool-versions.env`、`Makefile` を作成 → ADR-0004
- 初回 `make verify`: PASS=4 SKIP=20 FAIL=0(green)

**詰まり③: Goツールチェーンがamd64版でGCクラッシュ(SIGSEGV / bad pointer in Go heap)**
- 症状: `go install` / `go run` がランタイムパニック。GODEBUG=http2client=0、
  asyncpreemptoff=1、GOMAXPROCS=1 いずれも効果なし
- 原因: カーネルは aarch64(Docker Desktop VM)なのに `/usr/local/go` が
  **linux/amd64版**(エミュレーション実行)。Terraformも同様にamd64だった
- 解決: go1.26.4 linux-arm64 と terraform 1.15.7 linux_arm64 を公式配布物から
  取得して差し替え(sudo)。`go run` でHTTP取得まで動作確認済み
- 教訓: 「ツールが存在する」だけでなく「アーキテクチャが一致する」ことも
  環境検証に含めるべき(ワークフロー資料のオンボーディング節に反映する)
- イテレーション1完了コミット: `543acbd`(verify: PASS=4 SKIP=20 FAIL=0)

### イテレーション2: ワークフロー戦略資料 + 中核ADR

**実施:**
- ADR-0005(題材=ミニカンバンボード)、0006(参考ナレッジの検証:
  「シフトレフト⇒E2E」の飛躍を指摘し、テストピラミッド+受入テスト先行に修正)、
  0007(ヘキサゴナル+サーバレス)、0008(モデル割当3軸基準)、0009(GitHub構成、Projects不採用)
- `docs/workflow-strategy.md`(Mermaid 5図: 全体フロー/ゲート層/状態機械/ハーネス/シーケンス)
- `docs/github-migration.md`(実GitHub移行手順)
- Mermaid構文検証を G5.5 として実装(mermaid+jsdomパーサ)。壊れた図で検出することを
  ネガティブテストで確認済み
- `make verify`: PASS=5 SKIP=20 FAIL=0(green)

**振り返り(イテレーション2):** 資料内の相対リンク切れはゲートで検出されない。
docs/deployment.md は未作成のままリンクされている(イテレーション6で作成予定)。
リンクチェックをG5に足すか検討 → イテレーション7(自己修正)の候補として記録
