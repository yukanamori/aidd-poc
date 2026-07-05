# レビュー記録: T-002 タスク作成

- 日付: 2026-07-05
- レビュアー: reviewer(claude-fable-5、ADR-0008)
- 実装者: implementer(claude-sonnet サブエージェント)

## 判定: 承認

## テスト改変の有無

- **固定テスト6ファイル: 無改変**(git diffで確認)。
- 例外: `App.create.test.tsx` のprettier整形1件は test-author(親セッション)が実施。
  内容・アサーション変更なし
- implementerが補完テスト2件(`App.extra.test.tsx` / `client.create.test.ts`)を追加。
  カバレッジ閾値(branches 70%)回復目的。既存テストの弱体化ではなく実挙動の追加検証
  であることを確認し許容。ただし「implementerのテスト追加可否」は契約が曖昧
  → 振り返りで契約を明文化する

## 検査結果

1. **受入基準との突合**: E2E 1本 + BE単体(VO境界値/ユースケース/API契約3種)+
   FE単体(フォーム無効化/エラー表示)がすべてテストとして存在し、実装がGREEN
2. **層構造**: domain=stdlibのみ(unicode/utf8で正しくルーン数計測)。
   app→port経由。handler にドメインルールなし。違反なし
3. **エラー設計**: sentinel(ErrInvalidTitle)+ errors.Is マッピング。妥当
4. **注視点**: newTaskID の時刻フォールバックは衝突理論値があるが、crypto/rand失敗は
   実質発生しない。許容
5. **特筆**: implementerは自分に編集権限のないテストファイル起因のG1.3 FAILを
   「修正せず報告」した。ガードレール(テスト改変禁止)が正しく機能した証跡

## 指摘(非ブロッキング)

- CreateTask の時刻が time.Now() 直参照(クロック注入なし)。T-003以降で
  UpdatedAt検証が必要になったら注入に変える
