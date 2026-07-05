#!/usr/bin/env bash
# PRシミュレーション(GitHub PR + required check のローカル代替。ADR-0003/0009)
# feat/T-NNN ブランチ上で実行する。
#   1. 作業ツリーがクリーンであること
#   2. レビュー記録 tickets/reviews/T-NNN-review.md に「判定: 承認」があること
#   3. make verify が green であること
# を検証し、すべて満たす場合のみ main へ --no-ff マージする(証跡付き)。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

id="${1:?チケットID必須 (例: pr.sh T-001)}"
branch=$(git branch --show-current)
[ "$branch" = "feat/$id" ] || { echo "NG: 現在のブランチ($branch)がfeat/$id ではない"; exit 1; }
[ -z "$(git status --porcelain)" ] || { echo "NG: 未コミットの変更がある"; exit 1; }

f=$(compgen -G "tickets/$id-*.md" | head -1)
[ -n "$f" ] || { echo "NG: チケット $id が見つからない"; exit 1; }
grep -q '^status: review$' "$f" || { echo "NG: チケットstatusがreviewではない(ticket.sh review $id を先に実行)"; exit 1; }

review="tickets/reviews/$id-review.md"
[ -f "$review" ] || { echo "NG: レビュー記録 $review がない(reviewerエージェントのレビューが必要)"; exit 1; }
grep -q '判定: 承認' "$review" || { echo "NG: レビューが承認になっていない"; exit 1; }

echo "=== CI gate (make verify) ==="
log=$(mktemp)
if ! make verify 2>&1 | tee "$log"; then
  echo "NG: 品質ゲートFAIL。マージ不可"; exit 1
fi
summary=$(grep -E '^PASS=' "$log" | tail -1)

title=$(grep -m1 '^title:' "$f" | cut -d' ' -f2-)
sed -i 's/^status: review$/status: done/' "$f"
git add "$f" && git commit -q -m "$id: クローズ(status: done)"

git checkout -q main
git merge --no-ff -q "feat/$id" -m "PR: $id $title

Ticket: $f
Gates: $summary
Reviewed-by: reviewer agent ($review)

Co-Authored-By: Claude Fable 5 <noreply@anthropic.com>"
rm -f "$log"
echo "OK: $id を main へマージ(--no-ff)。証跡: git log --first-parent main / $review"
