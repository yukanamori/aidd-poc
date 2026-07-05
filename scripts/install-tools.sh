#!/usr/bin/env bash
# 品質ゲートで使うGoツール類を .tools/bin にバージョン固定でインストールする(G6.2)
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# shellcheck source=tool-versions.env
source "$ROOT/scripts/tool-versions.env"

export GOBIN="$ROOT/.tools/bin"
mkdir -p "$GOBIN"

have() { [ -x "$GOBIN/$1" ]; }

have staticcheck || go install "honnef.co/go/tools/cmd/staticcheck@$STATICCHECK_VERSION"
have gosec       || go install "github.com/securego/gosec/v2/cmd/gosec@$GOSEC_VERSION"
have govulncheck || go install "golang.org/x/vuln/cmd/govulncheck@$GOVULNCHECK_VERSION"
have actionlint  || go install "github.com/rhysd/actionlint/cmd/actionlint@$ACTIONLINT_VERSION"

echo "tools installed in $GOBIN:"
ls "$GOBIN"
