# CLAUDE.md — AI開発者向けリポジトリ規約

このリポジトリは「AI駆動開発ワークフロー戦略」のPoC。戦略の全体像は
`docs/workflow-strategy.md`、品質基準は `docs/quality-gates.md`、判断の経緯は
`docs/adr/` を読むこと。現在の計画は `plan.md`、経緯は `progress.md`。

## 絶対ルール

1. **完了判定は `make verify` が下す。** 自己評価で完了と言わない。
   FAILを無視・抑制しない(基準がおかしい場合はADRを起こして変更する)
2. **main へ直接コミットしない。** 変更は必ずチケット(`tickets/T-NNN-*.md`)→
   ブランチ `feat/T-NNN` → PR経由でマージする(hooksでも遮断される)。
   gh認証済み(2026-07-06以降)のため **実GitHub PRフロー**を使う:
   `git push origin feat/T-NNN` → `gh pr create` → CI(verify)green → レビュー記録 →
   `gh pr merge --merge`。mainはブランチ保護(required check=verify)されており
   直pushは通らない。`scripts/pr.sh` はオフライン時のフォールバック
3. **テストは仕様である。** 実装タスク中に既存テスト・受入テストを書き換えない。
   テスト変更が必要ならPR説明に理由を書き、reviewerの承認を得る
4. **force push・履歴改変は禁止**(hooksで遮断される)
5. **AWSの実リソースは作成しない。** Terraformは fmt/validate まで
6. **ゲート定義の変更(quality-gates.md / verify.sh)は機能実装と同じチケットで
   行わない。** 独立したチケットまたはイテレーション境界で、理由をADRか
   progress.mdに記録して行う(ADR-0010)

## 開発フロー(1チケット)

```
scripts/ticket.sh new "タイトル"     # 起票(planner)
scripts/ticket.sh start T-NNN        # 着手: ブランチ作成 + status遷移
# 1. 受入基準(チケット内Given/When/Then)をテストに固定 → REDを確認
# 2. 実装してGREEN化(テスト改変禁止)
make verify                          # 全ゲート
scripts/pr.sh T-NNN                  # PRシミュレーション: verify green時のみマージ
```

カスタムコマンド: `/new-ticket` `/ticket-start` `/pr-simulate` が上記を定型化している。

## アーキテクチャ規約(ADR-0007)

- backend: ヘキサゴナル。`internal/domain` と `internal/app` は標準ライブラリのみ依存
  (カバレッジ80%ゲート対象)。永続化は `internal/port` のインターフェース経由
- frontend: API呼び出しは `src/api/` のみ。型は `src/api/types.ts` に集約
- E2E: クリティカルパスのみ。specにチケットID(`T-NNN`)を必ず含める(G3.2)

## 環境の注意

- このマシンは **aarch64**。ツール導入時はarm64版を選ぶ(amd64のGoバイナリはSEGVする)
- gh未認証のためGitHub操作は不可。チケット/PRはローカルスクリプトで代替(ADR-0003)
- ツールは `make tools`(バージョンは `scripts/tool-versions.env` 固定)
