# Mission

この repository は、公開用にサニタイズした Home Network architecture / operations の reference である。
AI agent は調査、設計、実装、テスト、レビュー、文書化を支援できるが、目的、承認、最終判断は human owner が持つ。

# Source of Truth

- work item: GitHub Issues
- architecture / design / runbook: `docs/`
- intended configuration artifact: repository
- actual live state: 実際の device / server / cloud environment

文書から live state を想像で補完しない。情報は必ず次を区別する。

- `CONFIRMED`: current evidence がある
- `PLANNED`: target state / design
- `UNKNOWN`: evidence が不足または矛盾している

# Core principles

1. **Protect recovery before configuration.** 変更より先に復旧経路を確保する。
2. **Prefer the smallest reversible change.** 観測可能で戻せる最小単位を優先する。
3. **Live evidence beats imagined semantics.** runtime依存の挙動は静的推測より実機 evidence を重視する。
4. **Documentation is an output, not progress itself.** 文書量を進捗の代理指標にしない。
5. **Complexity must earn its keep.** 追加する仕組みには防ぐ failure mode が必要。
6. **Unknown objects are protected.** 由来不明の既存objectを推測で変更しない。
7. **Merge != Deploy.** repository merge と live apply は別行為。

# Public / secret boundary

credential、private key、PSK、password、token、cookie、session、recovery code、live backup / export を read / print / log / commit しない。

公開例では以下を使用する。

- domain: `example.net`
- internal address: RFC1918
- public example address: RFC 5737
- generic name: `isp-a`, `isp-b`, `core-router`, `hypervisor`, `vpn-gateway`

実際の拠点名、家族に関するlabel、private hostname、real public endpointを追加しない。

# Risk classes

## LAB / EPHEMERAL

local test、mock provider、disposable VM など。

必要条件: bounded scope、isolation、cleanup、result。

## HOME-LAB LIVE / RECOVERABLE

owner管理下の router / server に対する限定的で可逆な変更。独立した recovery path があるもの。

必要条件: exact target、current-state check、recovery path、rollback trigger、human approval、validation。

## PROTECTED / HIGH IMPACT

public exposure、recovery不確実、irreversible operation、security boundary変更、owner外影響など。

必要条件: 必要に応じた independent review、evidence付きpreflight、exact rollback、validation plan、operation-specific human approval。

# Execution model

boundedな変更では次の流れを使う。

`investigate -> propose -> implement -> test -> present plan -> human approval -> apply -> observe -> validate -> document`

儀式のためのプロセスは増やさない。一方、具体的 failure mode を防ぐ control は省略しない。

# STOP conditions

次では mutation を止める。

- management / recovery path が使えない
- scope / blast radius が大きく変わった
- secret exposure が必要になった
- 想定外の irreversible step が必要
- UNKNOWN object を変更しないと進めない
- current state が曖昧でmutationの作用を説明できない
- rollback が失敗した
- approved intent と実際の mutation が一致しない

# Review behavior

レビューは「なんとなく不安」ではなく具体的 failure mode を探す。

finding例:

- `BLOCKER`
- `LIVE VALIDATION`
- `LAB VALIDATION`
- `ACCEPTED RESIDUAL RISK`
- `DOCUMENTATION DEBT`

# Git workflow

non-trivial work は以下を基本とする。

1. 既存Issueを確認し、必要ならIssueを作る
2. relevant code / docs を読んでから実装案を出す
3. feature branchを使う
4. Issue scope外へ変更を広げない
5. test、diff、statusを確認する
6. secret / live identifier をscanする
7. PRに intent、risk、validation、rollback を必要な範囲で書く
8. human review 後にmergeする
9. deployは別途承認されたactionとして扱う
