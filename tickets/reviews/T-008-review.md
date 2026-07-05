# レビュー記録: T-008 CI環境でのverify再現性

- 日付: 2026-07-06
- レビュアー: reviewer(claude-fable-5、ADR-0008)
- 実装者: architect(claude-fable-5=本セッション。CIハーネス修正)

## 判定: 承認

## テスト改変の有無

- なし。REDは実CIの失敗ラン(run 28755697069: G3.1/G4.1/G4.2 FAIL)

## 検査結果

1. **G4対策**: setup-terraform@v3 を追加。バージョンは tool-versions.env から
   GITHUB_OUTPUT 経由で読むため二重管理にならない(G6.2の趣旨と整合)。
   terraform_wrapper: false で -chdir 実行への干渉を回避
2. **G3.1対策**: 起動待ちを10秒→30秒に拡大し、失敗時にサーバログを出力
   (診断可能性の向上)。ローカル `make verify` は FAIL=0 のまま
3. **ゲート基準の変更なし**(CLAUDE.md ルール6遵守。実行環境の修正のみ)
4. 最終確認(実CIのsuccess)はマージ後のpushでしか検証できないため、
   マージ後に `gh run watch` で確認し progress.md に記録する
