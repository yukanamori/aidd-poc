# AI駆動開発ワークフロー戦略 PoC

AIエージェント(Claude Code)が自律的にWebアプリを開発するためのワークフロー戦略を
設計し、**その戦略自身に従って**題材アプリ(ミニカンバンボード)を開発・検証した
リポジトリ。戦略設計→PoC→自己修正まで、人間の介在なしに実施された。

## 成果物マップ

| 成果物 | 場所 |
|---|---|
| ① ワークフロー戦略 説明資料(Mermaid図付き) | [docs/workflow-strategy.md](docs/workflow-strategy.md) |
| ② ADR一式(題材選定・品質基準・モデル割当・ナレッジ反証 ほか) | [docs/adr/](docs/adr/) |
| ③ 動作するPoC | [frontend/](frontend/) [backend/](backend/) [e2e/](e2e/) [infra/](infra/) |
| ③′ チケット駆動パイプライン | [tickets/](tickets/) [scripts/](scripts/) [.github/workflows/](.github/workflows/) [.claude/](.claude/) |
| ④ 振り返りレポート | [retrospective.md](retrospective.md) |
| 品質ゲート定義(フェーズ0) | [docs/quality-gates.md](docs/quality-gates.md) |
| 計画・進捗の一次記録 | [plan.md](plan.md) / [progress.md](progress.md) |

## ワークフローの証跡

7チケット(T-001〜T-007)すべてが「チケット→ブランチ→受入テスト固定(RED)→
実装(GREEN)→レビュー記録→CI green→`--no-ff`マージ」で完了している。

```bash
git log --graph --first-parent main   # PR: T-NNN のマージコミット列
bash scripts/ticket.sh list           # 全チケット done
ls tickets/reviews/                   # レビュー記録(承認判定)
bash scripts/check-done.sh            # 終了条件の機械検証
```

> 注: gh CLI未認証環境のため、GitHub Issues/PRはローカルで忠実に模擬している
> (根拠と対応表: [ADR-0003](docs/adr/0003-gh未認証とdocker不在への対応.md)、
> 実GitHubへの移行手順: [docs/github-migration.md](docs/github-migration.md))。

## クイックスタート

```bash
make tools    # 解析ツール(バージョン固定)を .tools/bin へ
make verify   # 品質ゲート G1〜G6(28ゲート)を実行 — CIと同一
```

アプリをローカルで動かす:

```bash
(cd backend && go run ./cmd/server) &        # :8080
(cd frontend && npm ci && npx vite dev)      # :5173(/api は :8080 へproxy)
```

E2E(BE+FEを起動してPlaywright実行): `bash scripts/run-e2e.sh`

## 1チケットの開発フロー

```bash
bash scripts/ticket.sh new "タイトル"   # planner: 起票(受入基準/文脈/スコープ外を記入)
bash scripts/ticket.sh start T-NNN      # ブランチ作成
# test-author: 受入基準をテストに固定 → RED確認
# implementer: 実装で GREEN 化(テスト改変禁止)
bash scripts/ticket.sh review T-NNN     # reviewer: tickets/reviews/T-NNN-review.md に記録
bash scripts/pr.sh T-NNN                # verify green + 承認記録がある場合のみマージ
```

役割ごとのエージェント定義とモデル割当は [.claude/agents/](.claude/agents/) と
[ADR-0008](docs/adr/0008-サブエージェントへのモデル割り当て基準.md) を参照。
