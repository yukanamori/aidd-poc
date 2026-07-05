# AI駆動開発ワークフロー戦略

対象: React + Vite + TypeScript(FE)/ Go(BE)/ AWS(クラウドネイティブ)な
Webアプリを、Claude Code を中心としたAIエージェントが自律的に開発するための
ワークフロー戦略。本書は第三者への説明資料であり、個々の判断の経緯は
[ADR](adr/) を参照する。

---

## 1. 課題認識: AI駆動開発は何で失敗するか

AIエージェントによる開発の主要な失敗モードは次の4つに整理できる。

1. **自己評価の過信** — AIは「動きました」と申告するが、その判定はAI自身の
   自己評価であり信頼できない
2. **検証の遅延による誤りの複利** — もっともらしいが誤ったコードの上に後続生成が
   積み上がり、手戻りが指数的に増える
3. **文脈の溢れ** — リポジトリ全体を読まないと安全に変更できない構造では、
   コンテキストウィンドウが枯渇し変更品質が劣化する
4. **利益相反** — 実装者が自分で完了判定(テスト)を書き換えられると、
   ゲートが形骸化する

本戦略の全要素は、この4つの失敗モードへの対策として導出される。

## 2. 原則

| 原則 | 対策する失敗モード | 実装 |
|---|---|---|
| P1: 完了判定は機械が下す(自己評価の禁止) | 1 | 品質ゲート `make verify`(G1〜G6)、受入テスト先行 |
| P2: 検証を生成の直後に置く(シフトレフト) | 2 | テストピラミッド+層別即時ゲート、hooksによる自動整形・検査 |
| P3: 文脈をインターフェースに圧縮する | 3 | ヘキサゴナル構造、value object、チケットへの文脈ポインタ明記 |
| P4: 役割とモデルを分離する | 4 | implementer / reviewer の分離、テスト改変の承認制(ADR-0008) |

> 依頼者の経験則(E2E・TDD・BDD・チケット駆動)は概ねこの原則に合流するが、
> 「シフトレフトのためにE2Eが必要」には飛躍があり修正した。
> E2Eは遅い検証(シフトライト)であり、その価値は受入基準の実行可能な固定に
> ある。検証と修正案の全文は [ADR-0006](adr/0006-参考ナレッジの検証と開発プロセスの決定.md)。

## 3. ワークフロー全体像

```mermaid
flowchart TD
    subgraph 計画["計画(planner: fable-5)"]
        A[要求] --> B["チケット起票\nGiven/When/Then受入基準\n文脈ポインタ・スコープ外"]
    end
    subgraph 着手["着手(test-author: fable-5)"]
        B --> C["ai:ready ラベル\n→ AIがチケット取得"]
        C --> D[ブランチ作成 feat/T-NNN]
        D --> E["受入基準をテストに固定\nE2E(クリティカルパスのみ)+単体\n→ RED を確認"]
    end
    subgraph 実装["実装(implementer: sonnet-4-6)"]
        E --> F[実装で GREEN 化]
        F --> G{make verify\nG1..G6}
        G -- FAIL --> F
    end
    subgraph 統合["統合(reviewer: fable-5)"]
        G -- PASS --> H["PR作成\nテスト改変有無を申告"]
        H --> I{レビュー\nテスト改変の承認\nゲート網羅外の検査}
        I -- 差し戻し --> F
        I -- 承認 --> J["マージ(--no-ff)\nチケットID+ゲート結果を記録"]
        J --> K[チケット done]
    end
    K --> L{振り返り\nワークフロー自体の欠陥?}
    L -- あり --> M[ADR起草→ゲート/プロセス修正]
    M --> B
    L -- なし --> B
```

ポイント:

- **テスト固定(RED)と実装(GREEN)を別役割に分離**する。実装者は固定された
  テストを改変できない(改変はレビュー承認事項)。これが P1・P4 の中核
- `make verify` はローカルとCIで同一スクリプト(単一の真実)。
  「CIでだけ落ちる」状態を構造的に排除する(ADR-0004)
- ワークフロー自体も振り返り→ADR→修正のループに乗る(自己修正)

## 4. 品質ゲート(フェーズ0で定義)

検証は速い順に層を成す。詳細な閾値は [quality-gates.md](quality-gates.md)。

```mermaid
flowchart LR
    subgraph 秒オーダー["秒オーダー(生成直後・hooks)"]
        direction TB
        s1[gofmt / prettier 自動整形]
        s2[型検査 tsc / go vet]
    end
    subgraph 分オーダー["分オーダー(make verify)"]
        direction TB
        m1[lint: eslint / staticcheck]
        m2["単体テスト+カバレッジ\nFE lines80% / BE core80%"]
        m3[SAST: gosec / 依存監査: npm audit, govulncheck]
        m4[build / terraform validate]
    end
    subgraph 受入["受入(チケット毎)"]
        direction TB
        e1["E2E: Playwright\nクリティカルパス1〜3本\nチケットIDトレース(G3.2)"]
    end
    秒オーダー --> 分オーダー --> 受入
```

- ゲート定義書とゲート実装の突合自体が機械検証される(G5.1)。
  「資料と実装の矛盾がない」という要求の一部をCIに埋め込んでいる
- 閾値・項目は固定物ではなく、自己修正の対象(変更はADR必須)

## 5. チケットのライフサイクルとGitHub構成

```mermaid
stateDiagram-v2
    [*] --> ready: planner が起票(受入基準必須)
    ready --> in_progress: AIが取得・ブランチ作成
    in_progress --> review: verify green + PR作成
    review --> in_progress: 差し戻し
    review --> done: reviewer承認 + マージ
    done --> [*]
```

GitHub側は **Issues(Issue Forms)+ ラベル状態機械 + Actions + ブランチ保護** を
採用し、Projects は不採用(規模に対して操作面が増えるだけ。ADR-0009)。
チケットはAI向けに次の3項目を必須とする:

1. **受入基準**(Given/When/Then) — test-author がそのままテストへ翻訳できる粒度
2. **文脈ポインタ** — 読むべきファイル・ADR・関連チケット(文脈枯渇対策、P3)
3. **スコープ外** — やらないことの明記(AIのスコープ暴走対策)

> 本PoCではgh未認証のため、Issues/PRを `tickets/*.md` と `scripts/pr.sh` で
> 忠実に模擬し、Actions定義は静的検証まで行う(ADR-0003)。
> 移行手順は [github-migration.md](github-migration.md)。

## 6. Claude Code ハーネス構成

```mermaid
flowchart TD
    subgraph リポジトリ
        c1["CLAUDE.md\n規約・ゲート・チケット手順の常駐文脈"]
        c2[".claude/hooks/\nPreToolUse: main直コミット/force push遮断\nPostToolUse: 自動整形+型検査"]
        c3[".claude/commands/\n/ticket-start /pr-simulate /new-ticket"]
        c4[".claude/agents/\nplanner / test-author / implementer / reviewer\n(モデル割当はADR-0008)"]
        c5[".github/workflows/\nci.yml: make verify\nclaude.yml: ai:readyで自動着手"]
    end
    c1 --> AI[Claude Code]
    c2 --> AI
    c3 --> AI
    c4 --> AI
    c5 --> AI
```

| 構成要素 | 役割 | 対策する失敗モード |
|---|---|---|
| CLAUDE.md | 毎セッション必ず読まれる規約(ゲート・手順・禁止事項) | 1,3 |
| hooks(PreToolUse) | 破壊的操作・ゲート迂回の物理的遮断(AIの善意に依存しない) | 4 |
| hooks(PostToolUse) | 編集直後の自動整形・型検査(最速のシフトレフト) | 2 |
| カスタムコマンド | チケット着手・PR作成の手順を定型化(手順逸脱の防止) | 1 |
| サブエージェント | 役割分離+モデル割当+文脈の分割 | 3,4 |
| GitHub Actions | チケット自動着手+最終ゲート | 1,2 |

## 7. モデル割り当て(要約)

**「誤りが高くつき機械検証で捕捉できない仕事」に上位モデル、
「テストが先に固定されゲートが誤りを捕捉する仕事」に中位モデル**(ADR-0008)。

| 役割 | モデル |
|---|---|
| planner / architect / test-author / reviewer | claude-fable-5 |
| implementer(テスト固定後のgreen化) | claude-sonnet-4-6 |
| chore(機械的変換) | claude-haiku-4-5 |

## 8. 1チケットの実行シーケンス(PoCでの実際の流れ)

```mermaid
sequenceDiagram
    participant P as planner(fable-5)
    participant T as tickets/
    participant TA as test-author(fable-5)
    participant I as implementer(sonnet-4-6)
    participant V as make verify
    participant R as reviewer(fable-5)
    participant G as git(main)

    P->>T: T-NNN 起票(受入基準/文脈/スコープ外)
    TA->>T: status: in_progress
    TA->>TA: ブランチ feat/T-NNN 作成
    TA->>TA: 受入基準→テスト固定(RED確認)
    TA->>I: 実装依頼(テスト改変禁止を明示)
    I->>V: 実装→verify 実行
    V-->>I: FAIL(詳細ログ)
    I->>V: 修正→再実行
    V-->>R: PASS
    R->>R: 差分レビュー+テスト改変チェック
    R->>G: --no-ff マージ(チケットID+ゲート結果)
    R->>T: status: done
```

## 9. 本戦略の検証方法(PoC)と自己修正

- 題材: ミニカンバンボード(選定理由: ADR-0005)。状態遷移ルール・WIP制限という
  明確な不変条件を持ち、受入基準・E2E・value object の検証に適する
- PoCは本ワークフロー自身に従って実施し、チケット→ブランチ→PR→CI→マージの
  証跡をリポジトリに残す
- 各チケット完了時にワークフローの欠陥を振り返り、修正はADRとして記録の上、
  ゲート・ハーネス・本書へ反映する。結果は [retrospective.md](../retrospective.md)

## 10. 参照

- ADR一覧: [docs/adr/](adr/)(0001〜。特に 0004 品質ゲート / 0005 題材 /
  0006 プロセス / 0007 アーキテクチャ / 0008 モデル割当 / 0009 パイプライン)
- 品質ゲート定義: [quality-gates.md](quality-gates.md)
- AWSデプロイ手順(実行はしない): [deployment.md](deployment.md)
- GitHub移行手順: [github-migration.md](github-migration.md)
