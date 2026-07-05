---
id: T-004
title: Doing列のWIP制限(3件)
status: in_progress
labels: feature
created: 2026-07-05
---

## 受入基準

E2E(クリティカルパス):

- [ ] Given Doing列に3件のタスクがある When Todo列の4件目のカードで「→」を押す
      Then カードはTodo列に留まり、WIP制限のエラーメッセージが表示される

単体(ドメイン):

- [ ] Given Doing列に3件 When 4件目をdoingへ遷移 Then エラー(422、コード wip_limit)になる
- [ ] Given Doing列に2件 When 3件目をdoingへ遷移 Then 成功する
- [ ] Given Doing列に3件 When うち1件をdoneへ遷移 Then 成功する(流出は制限しない)

API契約:

- [ ] WIP超過時のレスポンスは 422 `{"error":{"code":"wip_limit", ...}}`

## 文脈ポインタ

- ADR-0005(Doing WIP制限=3件。制限値はdomain層の定数)
- T-003の遷移ルール実装(同じdomainのユースケースに制約を追加する)
- FEのエラー表示はT-002で作ったエラーメッセージ機構を再利用する

## スコープ外

- WIP制限値の設定UI・列ごとの可変制限
- Todo/Done列の件数制限
