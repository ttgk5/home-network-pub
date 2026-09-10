package dashboard

import "context"

// WanSelector is deliberately narrow. A caller can select one of the
// enumerated WAN targets; it cannot submit arbitrary router commands.
type WanSelector interface {
	State(ctx context.Context) (SelectorSnapshot, error)
	Select(ctx context.Context, target WanTarget) (ActionRecord, error)
}
