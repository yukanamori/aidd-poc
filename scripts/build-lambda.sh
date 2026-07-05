#!/usr/bin/env bash
# Lambdaデプロイパッケージ(backend/dist/lambda.zip)をビルドする。
# provided.al2023 / arm64 用。ハンドラ名は bootstrap 固定。
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

cd "$ROOT/backend"
mkdir -p dist
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' \
  -o dist/bootstrap ./cmd/lambda
(cd dist && rm -f lambda.zip && zip -q lambda.zip bootstrap)
echo "OK: backend/dist/lambda.zip ($(du -h dist/lambda.zip | cut -f1))"
