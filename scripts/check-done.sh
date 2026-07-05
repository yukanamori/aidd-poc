#!/usr/bin/env bash
# ミッション終了条件の機械検証。
#   1. 品質ゲートがグリーン(FAIL=0 かつ SKIP=0)
#   2. 説明資料・ADR・振り返りが揃い、突合チェック(G5.1/G5.7)が通る
#   3. チケット→ブランチ→PR→CI→マージの証跡がgit履歴とtickets/に残っている
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"
fails=0
ok() { echo "ok: $1"; }
ng() { echo "NG: $1"; fails=1; }

echo "=== 終了条件1: 品質ゲート ==="
out=$(make verify 2>&1 | tail -1)
echo "  $out"
echo "$out" | grep -qE 'FAIL=0' && echo "$out" | grep -qE 'SKIP=0' \
  && ok "全ゲートPASS(FAIL=0, SKIP=0)" || ng "ゲートが完全グリーンではない"

echo "=== 終了条件2: 成果物の存在と整合 ==="
for f in docs/workflow-strategy.md docs/quality-gates.md docs/deployment.md \
         docs/github-migration.md retrospective.md plan.md progress.md README.md; do
  [ -f "$f" ] && ok "$f" || ng "$f がない"
done
adrs=$(ls docs/adr/*.md 2>/dev/null | wc -l)
[ "$adrs" -ge 10 ] && ok "ADR ${adrs}本" || ng "ADRが10本未満($adrs)"

echo "=== 終了条件3: ワークフロー使用の証跡 ==="
merges=$(git log --first-parent main --oneline --merges | grep -c '^[0-9a-f]* PR: T-')
[ "$merges" -ge 5 ] && ok "PRマージコミット ${merges}件(チケット→ブランチ→マージ)" \
  || ng "PRマージが5件未満($merges)"

not_done=$(bash scripts/ticket.sh list | grep -cv ' done ' || true)
[ "$not_done" -eq 0 ] && ok "全チケットdone" || ng "未完了チケット ${not_done}件"

for t in $(bash scripts/ticket.sh list | awk '{print $1}'); do
  [ -f "tickets/reviews/$t-review.md" ] && grep -q '判定: 承認' "tickets/reviews/$t-review.md" \
    && ok "$t レビュー承認記録" || ng "$t のレビュー記録が不備"
done

# grep -q は早期終了でSIGPIPE→pipefailの偽陰性になるため、入力を消費する形にする
gates_in_merges=$(git log --first-parent main --merges --format=%B | grep -c 'Gates: PASS=')
[ "$gates_in_merges" -ge 5 ] \
  && ok "マージコミットにCI(verify)結果が記録されている(${gates_in_merges}件)" \
  || ng "マージコミットにゲート結果がない"

branches=$(git branch --list 'feat/T-*' | wc -l)
[ "$branches" -ge 5 ] && ok "featブランチ ${branches}本が履歴として残存" || ng "featブランチが残っていない"

echo
if [ $fails -eq 0 ]; then
  echo "=== すべての終了条件を満たしている ==="
else
  echo "=== 未達の終了条件がある ==="
fi
exit $fails
