#!/usr/bin/env bash
# チケット管理(GitHub Issuesのローカル代替。ADR-0003/0009)
# 使い方:
#   ticket.sh new "タイトル" [label,...]   起票(status: ready)
#   ticket.sh start T-NNN                  着手(feat/T-NNNブランチ作成 + in_progress)
#   ticket.sh review T-NNN                 レビュー依頼(review)
#   ticket.sh list                         一覧
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TICKETS="$ROOT/tickets"
mkdir -p "$TICKETS"

ticket_file() {
  local f
  f=$(compgen -G "$TICKETS/$1-*.md" | head -1) || true
  [ -n "${f:-}" ] || { echo "NG: チケット $1 が見つからない" >&2; exit 1; }
  echo "$f"
}

set_status() { # file from to
  grep -q "^status: $2$" "$1" || { echo "NG: statusが '$2' ではない($1)" >&2; exit 1; }
  sed -i "s/^status: $2$/status: $3/" "$1"
  echo "OK: $(basename "$1") status: $2 → $3"
}

case "${1:-}" in
  new)
    title="${2:?タイトル必須}"; labels="${3:-feature}"
    n=1
    while compgen -G "$TICKETS/T-$(printf '%03d' "$n")-*.md" >/dev/null; do n=$((n+1)); done
    id="T-$(printf '%03d' "$n")"
    # バイト切り詰めで多バイト文字が壊れないよう、iconv -c で不正シーケンスを除去する
    slug=$(echo "$title" | tr ' /:*?"<>|()' '-' | head -c 60 | iconv -c -f UTF-8 -t UTF-8)
    f="$TICKETS/$id-$slug.md"
    cat > "$f" <<EOF
---
id: $id
title: $title
status: ready
labels: $labels
created: $(date +%F)
---

## 受入基準

<!-- Given/When/Then 形式。E2E化するもの(クリティカルパス)と単体テスト化するものを区別する -->

- [ ] Given ... When ... Then ...

## 文脈ポインタ

<!-- 読むべきファイル・ADR・依存チケット -->

## スコープ外

<!-- 隣接するがやらないこと -->
EOF
    echo "OK: $f を起票(status: ready)。受入基準・文脈ポインタ・スコープ外を埋めること"
    ;;
  start)
    id="${2:?チケットID必須}"
    f=$(ticket_file "$id")
    branch="feat/$id"
    git -C "$ROOT" checkout -b "$branch" main
    set_status "$f" ready in_progress
    git -C "$ROOT" add "$f" && git -C "$ROOT" commit -q -m "$id: 着手(status: in_progress)"
    echo "OK: ブランチ $branch で作業開始。まず受入基準をテストに固定しREDを確認すること"
    ;;
  review)
    id="${2:?チケットID必須}"
    f=$(ticket_file "$id")
    set_status "$f" in_progress review
    ;;
  list)
    for f in "$TICKETS"/T-*.md; do
      [ -f "$f" ] || continue
      printf '%s  %-12s %s\n' "$(grep -m1 '^id:' "$f" | cut -d' ' -f2)" \
        "$(grep -m1 '^status:' "$f" | cut -d' ' -f2)" \
        "$(grep -m1 '^title:' "$f" | cut -d' ' -f2-)"
    done
    ;;
  *)
    echo "usage: ticket.sh new|start|review|list" >&2; exit 1;;
esac
