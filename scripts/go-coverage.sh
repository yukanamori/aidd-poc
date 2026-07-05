#!/usr/bin/env bash
# G2.6: バックエンドのコア層(internal/domain + internal/app)の statement coverage を
# 計測し、閾値(引数、デフォルト80)未満なら exit 1。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
THRESHOLD="${1:-80}"
PROFILE=$(mktemp)

cd "$ROOT/backend"
go test -coverprofile="$PROFILE" -coverpkg=./internal/domain/...,./internal/app/... \
  ./internal/... >/dev/null

# カバレッジプロファイル(mode行以降: file:range numstmt count)を集計する。
# 同一ブロックが複数テストパッケージ分出現するため、ブロック単位で「一度でも
# 実行されたか」に正規化してから合計する(二重計上の防止)
read -r total covered < <(awk '
  NR>1 && $0 ~ /internal\/(domain|app)\// {
    stmt[$1] = $2
    if ($3 > 0) hit[$1] = 1
  }
  END {
    for (k in stmt) { total += stmt[k]; if (hit[k]) covered += stmt[k] }
    print total+0, covered+0
  }' "$PROFILE")
rm -f "$PROFILE"

if [ "$total" -eq 0 ]; then
  echo "NG: domain/app に計測対象のステートメントがない"
  exit 1
fi
pct=$((covered * 100 / total))
echo "core coverage (domain+app): $covered/$total statements = ${pct}% (threshold ${THRESHOLD}%)"
[ "$pct" -ge "$THRESHOLD" ]
