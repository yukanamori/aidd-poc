# ADR-0009: チケット駆動パイプラインのGitHub構成

- 状態: 採択
- 日付: 2026-07-05

## 文脈

AIにタスクを取らせるチケット駆動パイプラインのGitHub側構成(Issues / Projects /
Actions 等の採否)を決める。gh未認証のため実行はローカル・シミュレーション
(ADR-0003)だが、構成は実GitHubへそのまま移行可能な形で設計する。

## 決定

### 採用するもの

| 要素 | 用途 | 採否理由 |
|---|---|---|
| **Issues + Issue Forms** | チケット。受入基準(Given/When/Then)・文脈ポインタ・スコープ外を必須フィールド化 | AI向けチケットの必須項目をフォームで強制でき、テンプレ逸脱を防げる |
| **ラベル状態機械** | `ai:ready → ai:in-progress → ai:review → done` | AIのタスク取得トリガと進行状態の可視化を最小構成で実現 |
| **Actions: ci.yml** | PR毎に `make verify` 実行(単一の真実) | ローカルゲートと同一スクリプトでCIを構成(ADR-0004) |
| **Actions: claude.yml** | `ai:ready` ラベル付与で claude-code-action がチケットを取得し、ブランチ作成→実装→PR作成 | チケット→実装の自動着手。実装はimplementer(sonnet)設定(ADR-0008) |
| **ブランチ保護(main)** | 直push禁止・required check = `verify`・force-push禁止 | ゲートを迂回する経路を構造的に塞ぐ |
| **PRテンプレート** | チケットID・受入基準の検証結果・テスト改変有無の申告欄 | reviewerの判断材料を定型化 |

### 採用しないもの

| 要素 | 不採用理由 |
|---|---|
| **GitHub Projects** | 状態はラベルで表現可能な規模。Projects追加はAPI操作面が増え、AIの操作対象(=誤操作面)を広げる割に情報が増えない。人間チームの可視化が必要になった段階で導入 |
| **Milestones** | PoCは単一マイルストーンのため不要 |
| **CODEOWNERS** | 人間レビュアー不在の前提。実運用移行時の推奨事項として資料に記載 |

### ローカル・シミュレーションとの対応(ADR-0003)

| GitHub | ローカル代替 |
|---|---|
| Issue(Forms) | `tickets/T-NNN-*.md`(フロントマター: id/title/status/labels + 受入基準セクション。形式はG5.4で機械検証) |
| ラベル状態機械 | フロントマターの `status` フィールド + `scripts/ticket.sh` で遷移 |
| PR + required check | `scripts/pr.sh`: verify green 時のみ `--no-ff` マージ。コミットメッセージにチケットID+ゲート結果を記録 |
| ブランチ保護 | `.claude/` の PreToolUse hook で main への直コミット・force push をブロック |

## 結果

- チケット→ブランチ→PR→CI→マージの証跡がgit履歴とtickets/の状態遷移として残る
- 実GitHub移行時の作業は「Issue Forms/workflows/保護設定の適用 + tickets/のIssue化」のみ
