#!/usr/bin/env bash
# G5.7: Markdownの相対リンク切れを検出する(docs/・ルート直下・tickets/)。
# http(s)/mailto/アンカーのみのリンクは対象外。#アンカーは除去して存在を確認する。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fails=0

files=$(find "$ROOT/docs" "$ROOT/tickets" -name '*.md' 2>/dev/null; ls "$ROOT"/*.md 2>/dev/null)

for f in $files; do
  dir=$(dirname "$f")
  # [text](target) を抽出(コードブロック内の誤検出は稀なので許容し、まず実在で判定)
  while IFS= read -r target; do
    [ -z "$target" ] && continue
    case "$target" in
      http://*|https://*|mailto:*|\#*) continue ;;
    esac
    path="${target%%#*}"
    [ -z "$path" ] && continue
    if [ ! -e "$dir/$path" ]; then
      echo "NG: $f → $target(存在しない)"
      fails=1
    fi
  done < <(grep -oE '\]\([^)]+\)' "$f" | sed 's/^](//; s/)$//')
done

[ $fails -eq 0 ] && echo "OK: 相対リンク切れなし"
exit $fails
