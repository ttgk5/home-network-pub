# Security boundaries

## Protected invariants

Issueが明示的に変更しない限り、次を維持する。

- public ingress は deny-by-default
- router management をInternetへ直接公開しない
- VPN-only LAN は通常WANへ黙ってfallbackしない
- remote management はauthenticated VPN pathを使う
- dashboardからarbitrary device commandを実行できない
- secretをGitへ保存しない
- UNKNOWNな既存objectを都合よく変更しない

## Dashboard boundary

デモdashboardは狭い `WanSelector` interface のみを使う。
Web layerが要求できるのは列挙済みの2つのWAN targetだけである。

RouterOS command、route expression、filename、shell inputなどの任意文字列は受け付けない。
public demoではproduction adapter自体をdisabledにしている。

UIが必要とする最小operationだけを公開し、underlying device command surfaceをそのまま公開しないための境界である。
