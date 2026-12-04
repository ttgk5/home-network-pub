# home-network

自宅ネットワーク／ホームラボを、単なる設定ファイル置き場ではなく **アーキテクチャ・運用・コードをまとめて管理する対象** として扱う例です。

この公開版は、実際に運用している非公開リポジトリの考え方をベースに、機微情報を除いて再構成した公開用リファレンスです。実ホスト名、回線事業者、公開IP、ドメイン、認証情報、個人的な拠点名などはすべて一般化しています。

## 何を見せたいリポジトリか

ポイントは「AIにコードを書かせました」ではありません。

このリポジトリ自体をAIのコンテキストとして渡し、次の作業ループにAIを入れています。

1. GitHub Issueで目的・制約・完了条件を定義する
2. AIがリポジトリのコードと文書を読んで現状を調査する
3. `CONFIRMED`（確認済み）／`PLANNED`（計画済み）／`UNKNOWN`（不明）を分ける
4. 影響範囲と復旧経路に応じて変更方法を決める
5. ブランチ／PRで実装、テスト、レビューを行う
6. 必要ならAIが文書も実装に追従させる
7. 意図、承認、最終判断は人間が持つ

つまり、**AIを一発回答の検索窓ではなく、仕事のループに追加する**ためのサンプルです。

## リポジトリの見どころ

- [`AGENTS.md`](AGENTS.md) — AIコーディング／運用エージェントに渡す基本ルール
- [`docs/ai-workflow.md`](docs/ai-workflow.md) — AIを実務ループに入れる考え方
- [`docs/architecture/topology.md`](docs/architecture/topology.md) — サニタイズ済み構成図
- [`docs/architecture/security-boundaries.md`](docs/architecture/security-boundaries.md) — 守るべき境界
- [`docs/operations/change-policy.md`](docs/operations/change-policy.md) — 変更とロールバックの考え方
- [`docs/operations/monitoring.md`](docs/operations/monitoring.md) — 監視設計（収集と操作の分離、状態モデル）
- [`docs/operations/wan-probe.md`](docs/operations/wan-probe.md) — WAN計測の設計（2段プローブと計測の落とし穴）
- [`docs/operations/alerting.md`](docs/operations/alerting.md) — アラート設計（通知の出口を監視対象に依存させない）
- [`docs/operations/case-link-vs-reachability.md`](docs/operations/case-link-vs-reachability.md) — 運用事例（回線周期断の切り分け）
- [`cmd/operations-dashboard`](cmd/operations-dashboard) — 動くWAN運用ダッシュボードのデモ
- [`examples/routeros`](examples/routeros) — 本番投入を想定しないRouterOS設定例

## 動かす

Go 1.23以上を想定しています。

```bash
go test ./...
go run ./cmd/operations-dashboard
```

`http://127.0.0.1:8080` を開くと、ISP-A／ISP-Bの切り替えを模擬するダッシュボードが動きます。

障害シナリオも指定できます。

```bash
DEMO_SCENARIO=fail-isp-a go run ./cmd/operations-dashboard
DEMO_SCENARIO=fail-isp-b go run ./cmd/operations-dashboard
```

デフォルトはモックプロバイダーです。**RouterOSや実環境には接続せず、設定変更も行いません。**

## このリポジトリをAIに読ませてみる

コード片をチャットへ貼るより、リポジトリ全体をコーディングエージェントに渡して、例えばこう聞きます。

- 「このシステムを新しく参加したエンジニア向けに説明して」
- 「確認できている事実、設計意図、不明点を分けて整理して」
- 「変更ポリシーが防ごうとしている障害パターンを列挙して」
- 「Issueの完了条件と実装・テストにズレがないかレビューして」
- 「Web APIから任意のRouterOSコマンドを実行できる経路がないか確認して」
- 「WANを3回線化するIssue案を作って。ただし実装はまだしないで」
- 「この設計から、安全性を落とさず削れる複雑性を探して」

**コンテキスト、制約、実装、テスト、運用ルールを同じ場所に置く**ことで、AIは単発のプロンプトではなく「プロジェクト」を読めるようになります。

## 公開版で消しているもの

このリポジトリには以下を保存しません。

- パスワード／トークン／Cookie／セッション情報／リカバリーコード
- 秘密鍵／PSK／VPNピアの認証材料
- 実環境の設定エクスポート／バックアップ
- 実際のグローバルIPアドレス
- 実際の公開DNS名
- 個人・家族・拠点を特定する名称
- 非公開環境の実ホスト名

IPアドレスはRFC 1918のプライベートアドレス、またはRFC 5737の文書用アドレスを使っています。

## 注意

これは個人運用のホームラボを題材にした参考例です。企業標準や万能なネットワーク設計を意図したものではありません。

**考え方はコピーしても、設定はそのまま本番へ貼らないでください。**
