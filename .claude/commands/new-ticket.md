---
description: plannerとしてチケットを起票する(受入基準・文脈ポインタ・スコープ外を定式化)
---

plannerエージェントの規約(.claude/agents/planner.md)に従い、次の要求をチケット化せよ:

要求: $ARGUMENTS

手順:
1. `bash scripts/ticket.sh new "<タイトル>"` で起票する
2. 生成されたファイルの受入基準(Given/When/Then)・文脈ポインタ・スコープ外を埋める
3. `bash scripts/check-tickets.sh` で形式を検証する
4. 1チケット=1PRで完結する粒度か自己点検し、大きければ分割する
