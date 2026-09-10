package dashboard

import "context"

// RouterOSWanSelector documents the production integration boundary without
// providing a live command path in the public repository.
type RouterOSWanSelector struct{}

func (RouterOSWanSelector) State(ctx context.Context) (SelectorSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return SelectorSnapshot{}, err
	}
	return SelectorSnapshot{Provider: "RouterOSWanSelector (disabled)", Demo: false}, ErrProductionDisabled
}

func (RouterOSWanSelector) Select(ctx context.Context, target WanTarget) (ActionRecord, error) {
	if err := ctx.Err(); err != nil {
		return ActionRecord{}, err
	}
	if target != WanISPA && target != WanISPB {
		return ActionRecord{}, ErrUnsupportedTarget
	}
	return ActionRecord{Target: target, TargetName: target.Label(), Result: "failed", Message: "Production integration is disabled in the public demo."}, ErrProductionDisabled
}
