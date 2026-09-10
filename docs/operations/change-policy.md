# Change policy

この repository は proportional control を採用する。
process量は、blast radius、reversibility、recovery path、security impact に比例させる。

## Normal workflow

non-trivial change は基本的に次の順序で扱う。

`Issue -> investigate -> design -> risk / recovery -> human approval -> apply -> validate -> document`

Merge と Deploy は別actionである。

## Live change前の最低限

- exact target
- intended outcome
- relevant current state
- 変更対象と独立した management / recovery path
- smallest reversible mutation
- rollback trigger
- rollback action
- positive validation
- 守るべきboundaryのno-regression validation

## Recovery before cleverness

技術的に美しい変更でも、recoveryが不明確なら準備不足である。

大規模な一括変更より、観測できて戻せる退屈な一手を優先する。

## Evidence labels

- `CONFIRMED`: current evidenceあり
- `PLANNED`: target design
- `UNKNOWN`: evidence不足

実装しやすいからという理由で `UNKNOWN` を事実扱いしない。

## Review questions

- どのfailure modeがあり得るか
- blast radiusはどこまでか
- 失敗時にも独立した管理経路は残るか
- もっと小さいmutationにできないか
- pressure下でも実行できるrollbackか
- changed pathを証明するtestは何か
- protected boundaryのno-regressionを何で確認するか
