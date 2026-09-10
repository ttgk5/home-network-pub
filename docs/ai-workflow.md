# AI-assisted workflow

## Repositoryをコンテキストにする

単発プロンプトには、履歴、制約、設計意図、evidenceが不足しがちである。
そこで repository にそれらを残し、人間とAIが同じcontextを繰り返し参照できるようにする。

```text
Human intent
   |
   v
Issue / constraints
   |
   v
AI investigation --> code + docs + tests
   |                     |
   +------ review <------+ 
            |
            v
      Human decision
            |
            v
      controlled apply
            |
            v
        validation
```

## AIに渡すもの

「何を作って」だけではなく、可能なら以下を渡す。

- current symptom / current state
- desired outcome
- known constraints
- 壊してはいけないもの
- current evidence
- UNKNOWNな点
- 調査だけなのか、実装まで許可するのか

## AIから返してほしいもの

次を分離するとレビューしやすい。

1. fact / evidence
2. assumption / unknown
3. proposed design
4. risk / failure mode
5. implementation
6. validation
7. rollback

## レビューで便利な問い

- 「この変更が失敗したと仮定して、最もありそうな原因を探して」
- 「Web endpointから任意device commandへ到達する経路がないか確認して」
- 「repository evidenceで裏付けられていない主張を列挙して」
- 「安全性を落とさず削れる複雑性を探して」
- 「Issueのacceptance criteriaと実装・testを比較して」

## AIを承認者にしない

「AIが安全と言った」はevidenceではない。

また、promptを完全にするためという理由でlive secretをAIへ渡さない。可能なら最初からsecretをrepository / model contextの外に置く設計にする。
