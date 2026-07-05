# 実GitHubへの移行手順

本PoCはgh未認証のためローカル・シミュレーションで運用している(ADR-0003)。
認証が得られた時点で、以下の手順でそのまま実GitHubへ移行できる。

## 前提

- `gh auth status` が成功すること(repo/workflow スコープ)

## 手順

1. **リポジトリ作成・push**
   ```bash
   gh repo create <owner>/aidd-poc --private --source . --push
   ```
2. **ラベル作成**(チケット状態機械。ADR-0009)
   ```bash
   for l in ai:ready ai:in-progress ai:review done; do gh label create "$l"; done
   ```
3. **チケットのIssue化** — `tickets/T-*.md` のフロントマターをタイトル・ラベルに
   変換して起票する
   ```bash
   bash scripts/tickets-to-issues.sh   # gh認証時のみ動作
   ```
4. **ブランチ保護** — main への直push禁止・required check に `verify` を指定・
   force push 禁止
   ```bash
   gh api -X PUT repos/{owner}/{repo}/branches/main/protection \
     -f required_status_checks[strict]=true \
     -f 'required_status_checks[checks][][context]=verify' \
     -F enforce_admins=true \
     -F allow_force_pushes=false -F allow_deletions=false \
     -F required_pull_request_reviews[required_approving_review_count]=0 \
     -F restrictions=null
   ```
5. **Actions有効化** — `.github/workflows/ci.yml`(PR毎 `make verify`)は
   push時点で有効。`claude.yml`(ai:readyラベルで自動着手)は
   `ANTHROPIC_API_KEY` をリポジトリシークレットに設定して有効化する
6. **以降の運用差分** — `scripts/pr.sh`(ローカルPRシミュレーション)の代わりに
   `gh pr create` + required check を使う。チケット遷移は `scripts/ticket.sh` の
   代わりにラベル操作で行う

## ローカル運用との対応表

ADR-0009 の対応表を参照。CIロジックは `make verify` に集約済みのため、
移行でテスト・ゲートの内容は一切変わらない。
