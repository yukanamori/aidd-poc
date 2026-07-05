#!/usr/bin/env bash
# ローカル専用の統合ゲート(T-010)。LocalStackの実DynamoDB APIに対する
# アダプタ統合テストと、LocalStackエンドポイントへの terraform plan を実行する。
# CIランナーにはLocalStackが無いため make verify(scripts/verify.sh)には含めない
# (CIへ組み込む場合は ci.yml への services 追加を別チケットで行う)。
# 実AWSには接続しない(CLAUDE.md 絶対ルール5)。
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TOOLS="$ROOT/.tools/bin"
export PATH="$TOOLS:$PATH"
# shellcheck source=tool-versions.env
source "$ROOT/scripts/tool-versions.env"

ENDPOINT="${DYNAMODB_ENDPOINT:-http://127.0.0.1:4566}"
CONTAINER=aidd-localstack

FAIL=0
SUMMARY=()

pass() { SUMMARY+=("PASS $1"); printf 'GATE %-6s PASS  %s\n' "$1" "$2"; }
fail() { SUMMARY+=("FAIL $1"); FAIL=1; printf 'GATE %-6s FAIL  %s\n' "$1" "$2"; }

gate() {
  local id="$1" desc="$2" cmd="$3" out rc
  out=$(bash -c "$cmd" 2>&1); rc=$?
  if [ $rc -eq 0 ]; then pass "$id" "$desc"; else
    fail "$id" "$desc"
    echo "----- $id output (tail) -----"
    echo "$out" | tail -40
    echo "-----------------------------"
  fi
}

### 前提: Docker(devcontainerのdocker-in-docker。未リビルドならここで止まる)
if ! docker info >/dev/null 2>&1; then
  echo "ERROR: docker が利用できません。devcontainerのリビルド(docker-in-docker feature)が必要です" >&2
  exit 1
fi

### LocalStack起動(既に応答するエンドポイントがあれば再利用する)
STARTED=0
if ! curl -fsS "$ENDPOINT/_localstack/health" >/dev/null 2>&1; then
  echo "--- LocalStack ($LOCALSTACK_IMAGE) を起動 ---"
  docker run -d --rm --name "$CONTAINER" -p 4566:4566 "$LOCALSTACK_IMAGE" >/dev/null || {
    echo "ERROR: LocalStackコンテナの起動に失敗しました" >&2; exit 1; }
  STARTED=1
  trap 'docker stop "$CONTAINER" >/dev/null 2>&1 || true' EXIT
fi
for _ in $(seq 1 60); do
  if curl -fsS "$ENDPOINT/_localstack/health" 2>/dev/null \
      | grep -qE '"dynamodb": *"(available|running)"'; then
    READY=1; break
  fi
  sleep 1
done
if [ "${READY:-0}" != 1 ]; then
  echo "ERROR: LocalStackのDynamoDBが起動しません($ENDPOINT)" >&2
  exit 1
fi

echo "=== integration gates (endpoint=$ENDPOINT started_container=$STARTED) ==="

### IT1: dynamodbアダプタ統合テスト(ビルドタグ integration。実LocalStack相手)
gate IT1 "dynamodbアダプタ統合テスト(LocalStack)" \
  "cd '$ROOT/backend' && DYNAMODB_ENDPOINT='$ENDPOINT' AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test \
   go test -tags integration -race -count=1 -run TestIntegration ./internal/adapter/dynamodb/"

### IT2: terraform plan(LocalStackエンドポイント。validateより深い検証。applyはしない)
gate IT2 "terraform plan(LocalStackエンドポイント)" \
  "terraform -chdir='$ROOT/infra' init -backend=false -input=false >/dev/null && \
   AWS_ENDPOINT_URL='$ENDPOINT' AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test AWS_REGION=ap-northeast-1 \
   terraform -chdir='$ROOT/infra' plan -input=false -lock=false >/dev/null"

echo
echo "=== summary ==="
printf '%s\n' "${SUMMARY[@]}"
echo "PASS=$(printf '%s\n' "${SUMMARY[@]}" | grep -c '^PASS') FAIL=$(printf '%s\n' "${SUMMARY[@]}" | grep -c '^FAIL')"
exit $FAIL
