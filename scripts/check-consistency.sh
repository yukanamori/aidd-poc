#!/usr/bin/env bash
# G5.1: docs/quality-gates.md に列挙された全ゲートIDが scripts/verify.sh に実装として
# 存在することを突合する(資料と実装の矛盾検出)。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DOC="$ROOT/docs/quality-gates.md"
IMPL="$ROOT/scripts/verify.sh"

ids=$(grep -oE '^\| G[0-9]+\.[0-9]+' "$DOC" | tr -d '| ' | sort -u)
[ -n "$ids" ] || { echo "NG: $DOC からゲートIDを抽出できない"; exit 1; }

missing=0
for id in $ids; do
  if ! grep -q "$id" "$IMPL"; then
    echo "NG: ゲート $id が $IMPL に存在しない"
    missing=1
  fi
done
[ $missing -eq 0 ] && echo "OK: $(echo "$ids" | wc -l) 個のゲートIDすべてが実装に存在"
exit $missing
