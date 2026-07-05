#!/usr/bin/env bash
# tickets/*.md を GitHub Issues に変換する(実GitHub移行用。docs/github-migration.md 手順3)。
# gh認証済み環境でのみ動作する。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

gh auth status >/dev/null 2>&1 || { echo "NG: gh 未認証(ADR-0003参照)"; exit 1; }

status_label() {
  case "$1" in
    ready) echo "ai:ready" ;;
    in_progress) echo "ai:in-progress" ;;
    review) echo "ai:review" ;;
    done) echo "done" ;;
  esac
}

for f in "$ROOT"/tickets/T-*.md; do
  [ -f "$f" ] || continue
  id=$(grep -m1 '^id: ' "$f" | cut -d' ' -f2)
  title=$(grep -m1 '^title: ' "$f" | cut -d' ' -f2-)
  status=$(grep -m1 '^status: ' "$f" | cut -d' ' -f2)
  labels=$(grep -m1 '^labels: ' "$f" | cut -d' ' -f2)
  body=$(sed '1,/^---$/d; 1,/^---$/d' "$f")

  gh issue create \
    --title "$id: $title" \
    --label "$labels,$(status_label "$status")" \
    --body "$body

---
_移行元: \`$(basename "$f")\`(ローカル運用の証跡はgit履歴を参照)_"
  echo "OK: $id を起票"
done
