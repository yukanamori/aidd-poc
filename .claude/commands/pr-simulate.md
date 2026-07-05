---
description: PRシミュレーション(reviewerレビュー→verify→--no-ffマージ)
---

チケット $ARGUMENTS のPRを処理せよ:

1. **reviewer** エージェントの規約(.claude/agents/reviewer.md)に従い
   `git diff main...HEAD` をレビューし、結果を
   `tickets/reviews/$ARGUMENTS-review.md` に記録する
   (必須項目: 判定: 承認/差し戻し、テスト改変の有無、指摘事項)
2. 差し戻しの場合は implementer に修正を依頼し、1に戻る
3. 承認の場合 `bash scripts/pr.sh $ARGUMENTS` を実行する
   (verify green を機械検証した上で main へ --no-ff マージされる)
