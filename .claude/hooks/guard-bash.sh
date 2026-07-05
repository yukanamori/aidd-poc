#!/usr/bin/env bash
# PreToolUse(Bash)ガード: ゲート迂回・破壊的操作を遮断する。
# stdin: hook JSON({tool_input:{command:...}})。exit 2 でブロック(stderrがAIに渡る)。
set -uo pipefail

cmd=$(jq -r '.tool_input.command // empty' 2>/dev/null)
[ -z "$cmd" ] && exit 0

deny() { echo "BLOCKED(guard-bash): $1" >&2; exit 2; }

# 1) force push / 履歴改変の禁止(ミッション制約)
echo "$cmd" | grep -qE 'push[^|;&]*(--force|-f\b|--force-with-lease)' && deny "force pushは禁止(CLAUDE.md ルール4)"
echo "$cmd" | grep -qE 'git\s+(filter-branch|filter-repo)' && deny "履歴改変は禁止(CLAUDE.md ルール4)"
echo "$cmd" | grep -qE 'git\s+reset\s+--hard\s+\S*(origin/main|main[~^])' && deny "mainの履歴巻き戻しは禁止"

# 2) mainブランチへの直接コミットの禁止(pr.sh のマージコミットは許可)
if echo "$cmd" | grep -qE '(^|[;&|]\s*)git\s+commit' && ! echo "$cmd" | grep -q 'pr.sh'; then
  branch=$(git -C "${CLAUDE_PROJECT_DIR:-.}" branch --show-current 2>/dev/null)
  if [ "$branch" = "main" ]; then
    # アプリコード(FE/BE/E2E/IaC)のmain直コミットは無条件で禁止
    if git -C "${CLAUDE_PROJECT_DIR:-.}" diff --cached --name-only 2>/dev/null | grep -qE '^(frontend|backend|e2e|infra)/'; then
      deny "アプリコードのmain直コミットは禁止。チケット→ブランチ経由にすること(CLAUDE.md ルール2)"
    fi
    # ハーネス・ドキュメント等のメタ作業のみ、環境変数の明示で許可
    [ "${AIDD_ALLOW_MAIN_COMMIT:-0}" = "1" ] || deny "mainへの直接コミットは禁止。scripts/ticket.sh start でブランチを作成すること(CLAUDE.md ルール2)。ドキュメント/ハーネスのみの変更なら AIDD_ALLOW_MAIN_COMMIT=1 を付けて再実行"
  fi
fi

# 3) テスト・ゲートの無効化パターン
echo "$cmd" | grep -qE '\-\-no-verify' && deny "--no-verify によるフック迂回は禁止"

exit 0
