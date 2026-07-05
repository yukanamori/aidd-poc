#!/usr/bin/env bash
# G5.4: チケット形式の機械検証。フロントマター必須フィールドと
# 必須セクション(受入基準のGiven/When/Then、文脈ポインタ、スコープ外)を検査する。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fails=0

for f in "$ROOT"/tickets/T-*.md; do
  [ -f "$f" ] || continue
  base=$(basename "$f")
  id_in_name=$(echo "$base" | grep -oE '^T-[0-9]+')
  err() { echo "NG: $base — $1"; fails=1; }

  grep -q "^id: $id_in_name$" "$f" || err "frontmatter idがファイル名と不一致"
  grep -q '^title: .' "$f" || err "titleが空"
  grep -qE '^status: (ready|in_progress|review|done)$' "$f" || err "statusが不正"
  grep -q '^labels: .' "$f" || err "labelsが空"
  grep -q '^## 受入基準' "$f" || err "受入基準セクションがない"
  grep -q 'Given' "$f" && grep -q 'When' "$f" && grep -q 'Then' "$f" || err "Given/When/Thenがない"
  grep -q '^## 文脈ポインタ' "$f" || err "文脈ポインタセクションがない"
  grep -q '^## スコープ外' "$f" || err "スコープ外セクションがない"

  # done チケットにはレビュー記録が必須
  if grep -q '^status: done$' "$f"; then
    [ -f "$ROOT/tickets/reviews/$id_in_name-review.md" ] || err "doneなのにレビュー記録がない"
  fi
done

[ $fails -eq 0 ] && echo "OK: 全チケットが形式を満たす"
exit $fails
