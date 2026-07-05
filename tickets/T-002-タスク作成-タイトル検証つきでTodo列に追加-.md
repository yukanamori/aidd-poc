---
id: T-002
title: タスク作成(タイトル検証つきでTodo列に追加)
status: in_progress
labels: feature
created: 2026-07-05
---

## 受入基準

E2E(クリティカルパス):

- [ ] Given 空のボード When 入力欄に「牛乳を買う」と入れ追加ボタンを押す
      Then Todo列にカード「牛乳を買う」が表示され、入力欄が空になる

単体(ドメイン: value object TaskTitle):

- [ ] Given 空文字/空白のみのタイトル When タスクを作成する Then エラー(400)になる
- [ ] Given 101文字のタイトル When タスクを作成する Then エラー(400)になる
- [ ] Given 100文字ちょうどのタイトル When タスクを作成する Then 成功する
- [ ] Given 正常なタイトル When `POST /api/tasks` Then 201で id/title/status=todo を持つ
      タスクが返り、`GET /api/tasks` に含まれる

FE単体:

- [ ] Given 入力欄が空 When 追加ボタンを見る Then 無効化されている
- [ ] Given APIが400を返す When 追加を試みる Then エラーメッセージが表示される

## 文脈ポインタ

- ADR-0005(ドメインルール)・ADR-0007(TaskTitleはinternal/domainのvalue object)
- T-001のスキャフォールド構造(internal/port/TaskRepository、adapter/memory)
- frontend/src/api/(APIクライアント追加はここのみ)

## スコープ外

- 状態遷移(T-003)・WIP制限(T-004)・削除(T-005)
- タイトルの編集機能
