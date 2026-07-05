#!/usr/bin/env bash
# G3.1: E2E実行。BE(インメモリアダプタ)とFE(vite preview)を起動して
# Playwright を回し、終了時に必ず両プロセスを片付ける。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

BE_PORT=8080
FE_PORT=4173

cleanup() {
  [ -n "${BE_PID:-}" ] && kill "$BE_PID" 2>/dev/null || true
  [ -n "${FE_PID:-}" ] && kill "$FE_PID" 2>/dev/null || true
  wait 2>/dev/null || true
}
trap cleanup EXIT

LOG_DIR=$(mktemp -d)

wait_for() { # url name logfile
  # CIの遅い環境を考慮して最大30秒待つ(T-008)。失敗時はサーバログを出して診断可能にする
  for _ in $(seq 1 60); do
    curl -sf "$1" >/dev/null 2>&1 && return 0
    sleep 0.5
  done
  echo "NG: $2 が起動しない($1)。ログ:"
  cat "$3" 2>/dev/null
  return 1
}

# バックエンド(インメモリ)。ビルド先は共有/tmpの固定パスを避ける(T-001レビュー指摘)
BIN_DIR=$(mktemp -d)
trap 'rm -rf "$BIN_DIR" "$LOG_DIR"; cleanup' EXIT
(cd "$ROOT/backend" && go build -o "$BIN_DIR/kanban-server" ./cmd/server)
PORT=$BE_PORT "$BIN_DIR/kanban-server" >"$LOG_DIR/backend.log" 2>&1 &
BE_PID=$!
wait_for "http://127.0.0.1:$BE_PORT/api/healthz" backend "$LOG_DIR/backend.log"

# フロントエンド(本番ビルド + preview。/api は preview.proxy でBEへ)
(cd "$ROOT/frontend" && npx vite build --logLevel error)
# --host 127.0.0.1 を明示する: CI環境ではlocalhostが::1(IPv6)に解決され、
# 既定バインドだと 127.0.0.1 へのヘルスチェック・Playwright接続が失敗する(T-009)
(cd "$ROOT/frontend" && npx vite preview --host 127.0.0.1 --port $FE_PORT --strictPort >"$LOG_DIR/frontend.log" 2>&1) &
FE_PID=$!
wait_for "http://127.0.0.1:$FE_PORT/" frontend "$LOG_DIR/frontend.log"

cd "$ROOT/e2e" && npx playwright test
