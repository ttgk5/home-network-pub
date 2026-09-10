# home-network

自宅ネットワーク / Home Lab を、単なる設定ファイル置き場ではなく **architecture + operations + code** として管理する例です。

この公開版は、実際に運用している private repository の考え方をベースにした **sanitized reference** です。実ホスト名、回線事業者、公開IP、ドメイン、認証情報、個人的な拠点名などはすべて一般化しています。

## 何を見せたいリポジトリか

ポイントは「AIにコードを書かせました」ではありません。

この repository 自体を AI のコンテキストとして渡し、次のループに AI を入れています。

1. GitHub Issue で目的・制約・完了条件を定義する
2. AI が repository のコードと文書を読んで現状を調査する
3. `CONFIRMED` / `PLANNED` / `UNKNOWN` を分ける
4. blast radius と recovery path に応じて変更方法を決める
5. branch / PR で実装、テスト、レビューを行う
6. 必要なら AI が文書も実装に追従させる
7. 意図、承認、最終判断は人間が持つ

つまり、**AIを一発回答の検索窓ではなく、仕事のループに追加する**ためのサンプルです。

## Repository tour

- [`AGENTS.md`](AGENTS.md) — AI coding / operations agent に渡す基本ルール
- [`docs/ai-workflow.md`](docs/ai-workflow.md) — AIを実務ループに入れる考え方
- [`docs/architecture/topology.md`](docs/architecture/topology.md) — サニタイズ済み構成図
- [`docs/architecture/security-boundaries.md`](docs/architecture/security-boundaries.md) — 守るべき境界
- [`docs/operations/change-policy.md`](docs/operations/change-policy.md) — 変更・rollbackの考え方
- [`cmd/operations-dashboard`](cmd/operations-dashboard) — 動くWAN運用ダッシュボードのデモ
- [`examples/routeros`](examples/routeros) — 非本番のRouterOS例

## 動かす

Go 1.23+ を想定しています。

```bash
go test ./...
go run ./cmd/operations-dashboard
```

`http://127.0.0.1:8080` を開くと、ISP-A / ISP-B の切替を模擬するダッシュボードが動きます。

障害シナリオも指定できます。

```bash
DEMO_SCENARIO=fail-isp-a go run ./cmd/operations-dashboard
DEMO_SCENARIO=fail-isp-b go run ./cmd/operations-dashboard
```

デフォルトは mock provider です。**RouterOS や実環境には接続せず、設定変更も行いません。**

## このrepoをAIに読ませてみる

コード片をチャットへ貼るより、repository 全体を coding agent に渡して、例えばこう聞きます。

- 「このシステムを新しく参加したエンジニア向けに説明して」
- 「事実、設計意図、不明点を分けて整理して」
- 「Change Policy が防ごうとしている failure mode を列挙して」
- 「Issue の完了条件と実装・テストにズレがないかレビューして」
- 「Web API から任意の RouterOS command を実行できる経路がないか確認して」
- 「WANを3回線化するIssue案を作って。ただし実装はまだしないで」
- 「この設計から、安全性を落とさず削れる複雑性を探して」

**context、制約、実装、test、運用ルールを同じ場所に置く**ことで、AIは単発のプロンプトではなく「プロジェクト」を読めるようになります。

## 公開版で消しているもの

この repository には以下を保存しません。

- password / token / cookie / session / recovery code
- private key / PSK / VPN peer material
- live configuration export / backup
- 実際の global IP address
- 実際の公開DNS名
- 個人・家族・拠点を特定する名称
- private環境の実ホスト名

IPは RFC1918 または RFC 5737 の documentation range を使っています。

## 注意

これは個人運用の Home Lab を題材にした reference です。企業標準や万能なネットワーク設計を意図したものではありません。

**考え方はコピーしても、設定はそのまま本番へ貼らないでください。**
