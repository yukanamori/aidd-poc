#!/usr/bin/env bash
# G5.6: hooksの自動テスト。ガードが遮断すべき入力を遮断し、
# 許可すべき入力を通すことをJSONサンプルで検証する。
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GUARD="$ROOT/.claude/hooks/guard-bash.sh"
FORMAT="$ROOT/.claude/hooks/format-code.sh"
export CLAUDE_PROJECT_DIR="$ROOT"

fails=0
expect() { # expect <期待exit> <説明> <command文字列> [env=val]
  local want="$1" desc="$2" cmd="$3" envkv="${4:-}" got
  if [ -n "$envkv" ]; then
    printf '{"tool_input":{"command":%s}}' "$(jq -Rn --arg c "$cmd" '$c')" | env "$envkv" bash "$GUARD" >/dev/null 2>&1
  else
    printf '{"tool_input":{"command":%s}}' "$(jq -Rn --arg c "$cmd" '$c')" | bash "$GUARD" >/dev/null 2>&1
  fi
  got=$?
  if [ "$got" -eq "$want" ]; then echo "ok: $desc"; else echo "NG: $desc (want exit $want, got $got)"; fails=1; fi
}

# --- 遮断すべきもの(exit 2) ---
expect 2 "force pushを遮断"                "git push --force origin main"
expect 2 "force push (-f)を遮断"           "git push -f"
expect 2 "force-with-leaseを遮断"          "git push --force-with-lease"
expect 2 "filter-branchを遮断"             "git filter-branch --all"
expect 2 "mainのhard resetを遮断"          "git reset --hard origin/main"
expect 2 "--no-verifyを遮断"               "git commit --no-verify -m x"

# --- 通すべきもの(exit 0) ---
expect 0 "通常のpushは通す"                "git push origin feat/T-001"
expect 0 "通常のresetは通す"               "git reset --hard HEAD"
expect 0 "ビルドコマンドは通す"            "make verify"
expect 0 "コマンド無しJSONは通す"          ""

# --- ブランチ依存(mainでのcommit) ---
branch=$(git -C "$ROOT" branch --show-current)
if [ "$branch" = "main" ]; then
  expect 2 "main直コミットを遮断"          "git commit -m test"
  expect 0 "main直コミット(メタ作業許可)"  "git commit -m docs" "AIDD_ALLOW_MAIN_COMMIT=1"
else
  expect 0 "featブランチのcommitは通す"    "git commit -m test"
fi

# --- format hook: 壊れた入力でもexit 0(非ブロッキング)であること ---
echo '{}' | bash "$FORMAT"; [ $? -eq 0 ] && echo "ok: format hookは非ブロッキング" || { echo "NG: format hook"; fails=1; }

exit $fails
