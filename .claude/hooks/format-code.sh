#!/usr/bin/env bash
# PostToolUse(Edit|Write)フック: 編集直後の自動整形+即時型検査(最速のシフトレフト)。
# 失敗してもブロックはしない(exit 0)が、型エラーはstderrでAIへフィードバックする。
set -uo pipefail

file=$(jq -r '.tool_input.file_path // empty' 2>/dev/null)
[ -z "$file" ] || [ ! -f "$file" ] && exit 0
ROOT="${CLAUDE_PROJECT_DIR:-$(pwd)}"

case "$file" in
  *.go)
    gofmt -w "$file" 2>/dev/null
    ;;
  */frontend/*.ts|*/frontend/*.tsx|*/frontend/*.css|*/e2e/*.ts)
    d="$ROOT/frontend"; [ "${file#*/e2e/}" != "$file" ] && d="$ROOT/e2e"
    if [ -d "$d/node_modules" ]; then
      (cd "$d" && npx prettier --write "$file" >/dev/null 2>&1)
    fi
    ;;
esac
exit 0
