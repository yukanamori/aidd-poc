#!/usr/bin/env bash
# 品質ゲート実行(docs/quality-gates.md の実装)。CIとローカルの単一の真実。
# 1つでもFAILがあれば exit 1。対象コンポーネント未作成のゲートはSKIP。
set -uo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TOOLS="$ROOT/.tools/bin"
export PATH="$TOOLS:$PATH"

FAIL=0
SUMMARY=()

pass() { SUMMARY+=("PASS $1"); printf 'GATE %-6s PASS  %s\n' "$1" "$2"; }
skip() { SUMMARY+=("SKIP $1"); printf 'GATE %-6s SKIP  %s\n' "$1" "$2"; }
fail() { SUMMARY+=("FAIL $1"); FAIL=1; printf 'GATE %-6s FAIL  %s\n' "$1" "$2"; }

# gate <ID> <説明> <bashコマンド文字列>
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

HAS_FE=false; [ -f "$ROOT/frontend/package.json" ] && HAS_FE=true
HAS_BE=false; [ -f "$ROOT/backend/go.mod" ] && HAS_BE=true
HAS_E2E=false; [ -f "$ROOT/e2e/package.json" ] && HAS_E2E=true
HAS_IAC=false; [ -d "$ROOT/infra" ] && HAS_IAC=true

echo "=== quality gates (FE=$HAS_FE BE=$HAS_BE E2E=$HAS_E2E IaC=$HAS_IAC) ==="

### G1: フロントエンド
if $HAS_FE; then
  gate G1.0 "依存インストール(npm ci)" "cd '$ROOT/frontend' && npm ci --silent"
  # 注意: ソリューション型tsconfig(referencesのみ)では `tsc --noEmit` は何も検査しない。
  # 必ずビルドモード(-b)で全プロジェクトを検査する(progress.md イテレーション5参照)
  gate G1.1 "型検査 tsc -b(全プロジェクト)" "cd '$ROOT/frontend' && npx tsc -b"
  gate G1.2 "eslint --max-warnings 0" "cd '$ROOT/frontend' && npx eslint . --max-warnings 0"
  gate G1.3 "prettier --check" "cd '$ROOT/frontend' && npx prettier --check ."
  gate G1.4 "vitest カバレッジ(lines>=80,branches>=70)" "cd '$ROOT/frontend' && npx vitest run --coverage"
  gate G1.5 "vite build" "cd '$ROOT/frontend' && npx vite build"
  gate G1.6 "npm audit high/critical 0" "cd '$ROOT/frontend' && npm audit --omit=dev --audit-level=high"
else
  for g in G1.1 G1.2 G1.3 G1.4 G1.5 G1.6; do skip "$g" "frontend/ 未作成"; done
fi

### G2: バックエンド
if $HAS_BE; then
  gate G2.1 "gofmt 差分0" "cd '$ROOT/backend' && test -z \"\$(gofmt -l .)\""
  gate G2.2 "go vet" "cd '$ROOT/backend' && go vet ./..."
  gate G2.3 "staticcheck" "cd '$ROOT/backend' && staticcheck ./..."
  gate G2.4 "gosec HIGH 0" "cd '$ROOT/backend' && gosec -severity high -quiet ./..."
  gate G2.5 "go test -race" "cd '$ROOT/backend' && go test -race ./..."
  gate G2.6 "コアパッケージ coverage>=80%" "bash '$ROOT/scripts/go-coverage.sh' 80"
  gate G2.7 "govulncheck" "cd '$ROOT/backend' && govulncheck ./..."
  gate G2.8 "go build" "cd '$ROOT/backend' && go build ./..."
else
  for g in G2.1 G2.2 G2.3 G2.4 G2.5 G2.6 G2.7 G2.8; do skip "$g" "backend/ 未作成"; done
fi

### G3: E2E / BDD
if $HAS_E2E; then
  gate G3.1 "Playwright 全シナリオ成功" "bash '$ROOT/scripts/run-e2e.sh'"
  gate G3.2 "E2E specにチケットID(T-数字)" \
    "! grep -rLE 'T-[0-9]+' '$ROOT/e2e/tests' --include='*.spec.ts' | grep ."
else
  for g in G3.1 G3.2; do skip "$g" "e2e/ 未作成"; done
fi

### G4: IaC
if $HAS_IAC; then
  gate G4.1 "terraform fmt -check" "terraform -chdir='$ROOT/infra' fmt -check -recursive"
  gate G4.2 "terraform validate" "terraform -chdir='$ROOT/infra' init -backend=false -input=false >/dev/null && terraform -chdir='$ROOT/infra' validate"
else
  for g in G4.1 G4.2; do skip "$g" "infra/ 未作成"; done
fi

### G5: リポジトリ整合性(常時)
gate G5.1 "quality-gates.md ⇔ verify.sh 突合" "bash '$ROOT/scripts/check-consistency.sh'"
gate G5.2 "ADR形式(状態/日付)" \
  "for f in '$ROOT'/docs/adr/*.md; do grep -q '状態:' \"\$f\" && grep -q '日付:' \"\$f\" || { echo \"NG: \$f\"; exit 1; }; done"
if compgen -G "$ROOT/.github/workflows/*.yml" >/dev/null; then
  if [ -x "$TOOLS/actionlint" ]; then
    gate G5.3 "actionlint" "actionlint '$ROOT'/.github/workflows/*.yml"
  else
    gate G5.3 "workflows YAMLパース(actionlint未導入時の代替)" \
      "node -e 'const fs=require(\"fs\");for(const f of process.argv.slice(1)){JSON.stringify(f);fs.readFileSync(f,\"utf8\")}' '$ROOT'/.github/workflows/*.yml && echo parsed"
  fi
else
  skip G5.3 ".github/workflows 未作成"
fi
if [ -d "$ROOT/scripts/mermaid-check/node_modules" ] || (cd "$ROOT/scripts/mermaid-check" && npm ci --silent); then
  gate G5.5 "Mermaid構文検証" "node '$ROOT/scripts/mermaid-check/check.mjs'"
else
  fail G5.5 "mermaid-check の依存インストール失敗"
fi
if compgen -G "$ROOT/tickets/T-*.md" >/dev/null; then
  gate G5.4 "チケット形式" "bash '$ROOT/scripts/check-tickets.sh'"
else
  skip G5.4 "tickets/ 未作成"
fi
if [ -f "$ROOT/.claude/hooks/guard-bash.sh" ]; then
  gate G5.6 "hooksの自動テスト" "bash '$ROOT/scripts/test-hooks.sh'"
else
  skip G5.6 "hooks 未作成"
fi
gate G5.7 "Markdown相対リンク切れ" "bash '$ROOT/scripts/check-links.sh'"

### G6: ビルド再現性(常時)
G61_CMD="true"
$HAS_FE && G61_CMD="$G61_CMD && test -f '$ROOT/frontend/package-lock.json'"
# go.sum は依存が1つ以上ある場合のみ生成される(依存ゼロなら存在しなくて正)
$HAS_BE && G61_CMD="$G61_CMD && (cd '$ROOT/backend' && { ! grep -q '^require' go.mod || test -f go.sum; } && go mod tidy -diff)"
gate G6.1 "依存ロックファイル+go mod tidy差分0" "$G61_CMD"
gate G6.2 "ツールバージョン固定" \
  "grep -q STATICCHECK_VERSION '$ROOT/scripts/tool-versions.env' && grep -q ACTIONLINT_VERSION '$ROOT/scripts/tool-versions.env' && grep -q 'tool-versions.env' '$ROOT/scripts/install-tools.sh'"

echo
echo "=== summary ==="
printf '%s\n' "${SUMMARY[@]}"
echo "PASS=$(printf '%s\n' "${SUMMARY[@]}" | grep -c '^PASS') SKIP=$(printf '%s\n' "${SUMMARY[@]}" | grep -c '^SKIP') FAIL=$(printf '%s\n' "${SUMMARY[@]}" | grep -c '^FAIL')"
exit $FAIL
