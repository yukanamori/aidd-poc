# 品質ゲート定義(フェーズ0)

エンタープライズレベルの品質を「機械検証可能な基準」として定義する。
すべてのゲートは `make verify`(実体: `scripts/verify.sh`)で実行され、
1つでも FAIL があれば exit 非0。CI(GitHub Actions)も同じ `make verify` を呼ぶ
(単一の真実。ADR-0003)。

- 各ゲートIDは `scripts/verify.sh` 内に同じ文字列で存在しなければならない
  (`scripts/check-consistency.sh` が本書とスクリプトを突合する = 本書自体が機械検証対象)。
- 対象コンポーネントが未作成の間は SKIP を許可する(SKIPは明示出力される)。
  コンポーネント作成後のSKIPはFAILとみなす設計(存在検出は自動)。
- 閾値・項目は自己修正の対象。変更はADRに記録する。

## ゲート一覧

### G1: フロントエンド(frontend/ 存在時)

| ID | 基準 | 合格条件 |
|----|------|----------|
| G1.1 | 型検査 | `tsc -b`(ビルドモード、referencesの全プロジェクト)がエラー0。※`tsc --noEmit` はソリューション型tsconfigでは何も検査しないため不可 |
| G1.2 | Lint | `eslint .` が warning 0(`--max-warnings 0`) |
| G1.3 | フォーマット | `prettier --check` 差分0 |
| G1.4 | 単体テスト+カバレッジ | `vitest run --coverage` 成功、lines ≥ 80% / branches ≥ 70%(vitest設定で強制) |
| G1.5 | ビルド | `vite build` 成功 |
| G1.6 | 依存監査 | `npm audit --omit=dev --audit-level=high` で high/critical 0 |

### G2: バックエンド(backend/ 存在時)

| ID | 基準 | 合格条件 |
|----|------|----------|
| G2.1 | フォーマット | `gofmt -l` の出力が空 |
| G2.2 | 静的解析 | `go vet ./...` エラー0 |
| G2.3 | Lint | `staticcheck ./...` エラー0 |
| G2.4 | SAST | `gosec ./...` で severity HIGH 以上 0 |
| G2.5 | 単体テスト | `go test -race ./...` 成功 |
| G2.6 | カバレッジ | ドメイン+アプリケーション層パッケージの statement coverage ≥ 80% |
| G2.7 | 脆弱性監査 | `govulncheck ./...` で到達可能な既知脆弱性 0 |
| G2.8 | ビルド | `go build ./...` 成功 |

### G3: E2E / BDD(e2e/ 存在時)

| ID | 基準 | 合格条件 |
|----|------|----------|
| G3.1 | 受入テスト | Playwright 全シナリオ成功(FE+BE実起動、インメモリアダプタ) |
| G3.2 | チケット追跡性 | 各E2E specファイルがチケットID(`T-\d+`)をアノテーションとして含む |

### G4: IaC(infra/ 存在時)

| ID | 基準 | 合格条件 |
|----|------|----------|
| G4.1 | フォーマット | `terraform fmt -check -recursive` 差分0 |
| G4.2 | 妥当性 | `terraform validate` 成功(init は backend無効・プラグインのみ) |

### G5: リポジトリ整合性(常時)

| ID | 基準 | 合格条件 |
|----|------|----------|
| G5.1 | 資料⇔実装の突合 | 本書の全ゲートIDが `scripts/verify.sh` に存在(`check-consistency.sh`) |
| G5.2 | ADR形式 | `docs/adr/*.md` 全件に `状態:` と `日付:` 行が存在 |
| G5.3 | Actions定義の構文 | `.github/workflows/*.yml` が actionlint(なければYAMLパース)を通る |
| G5.4 | チケット形式 | `tickets/*.md` 全件にフロントマター(id/title/status/受入基準)が存在 |
| G5.5 | Mermaid構文 | `docs/**/*.md` 等のmermaidブロックがmermaidパーサを通る(`scripts/mermaid-check/check.mjs`) |
| G5.6 | hooksの動作 | `scripts/test-hooks.sh` が全ケース成功(遮断すべき操作を遮断し、通すべき操作を通す) |
| G5.7 | リンク整合性 | `docs/` `tickets/` ルート直下のMarkdownに相対リンク切れがない(`scripts/check-links.sh`) |

### G6: ビルド再現性(常時)

| ID | 基準 | 合格条件 |
|----|------|----------|
| G6.1 | 依存ロック | `frontend/package-lock.json`(FE存在時)・`backend/go.sum`(BE存在時かつ依存が1つ以上ある場合)が存在し、`go mod tidy -diff` 差分0 |
| G6.2 | ツールバージョン固定 | Goツール類のバージョンが `scripts/tool-versions.env` に固定され、インストールはそれを参照 |

## 運用ルール

1. **マージゲート**: `scripts/pr.sh`(PRシミュレーション)は `make verify` green 以外でマージ不可
2. **証跡**: ゲート結果サマリはマージコミットメッセージに記録される
3. **自己修正**: ゲートが実態に合わない(過剰・過小)と判明した場合、ADRを起こして変更する。
   機能実装と同一チケットでのゲート変更は禁止(CLAUDE.md ルール6)
4. **fail-first検証**: 新しいゲートは導入時に一度「本物のエラー」を与えて FAIL することを
   確認してから信頼する(G1.1が `tsc --noEmit` の空回りで偽PASSしていた事故の再発防止。
   ADR-0010)
