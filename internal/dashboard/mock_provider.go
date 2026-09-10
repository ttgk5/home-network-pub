package dashboard

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type MockWanSelector struct {
	mu         sync.RWMutex
	active     WanTarget
	failTarget WanTarget
	lastAction *ActionRecord
}

func NewMockWanSelector(initial, failTarget WanTarget) *MockWanSelector {
	if initial != WanISPA && initial != WanISPB {
		initial = WanISPA
	}
	return &MockWanSelector{active: initial, failTarget: failTarget}
}

func (m *MockWanSelector) State(ctx context.Context) (SelectorSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return SelectorSnapshot{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return SelectorSnapshot{
		Active:     m.active,
		Provider:   "MockWanSelector",
		Demo:       true,
		LastAction: cloneAction(m.lastAction),
	}, nil
}

func (m *MockWanSelector) Select(ctx context.Context, target WanTarget) (ActionRecord, error) {
	if err := ctx.Err(); err != nil {
		return ActionRecord{}, err
	}
	if target != WanISPA && target != WanISPB {
		return ActionRecord{}, ErrUnsupportedTarget
	}

	action := ActionRecord{
		Target:     target,
		TargetName: target.Label(),
		OccurredAt: time.Now().UTC(),
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if target == m.failTarget {
		action.Result = "failed"
		action.Message = fmt.Sprintf("Demo selector refused %s; active WAN remains %s.", target.Label(), m.active.Label())
		m.lastAction = &action
		return action, ErrSelectorUnavailable
	}

	m.active = target
	action.Result = "success"
	action.Message = fmt.Sprintf("Demo selector selected %s. No router command was executed.", target.Label())
	m.lastAction = &action
	return action, nil
}

func cloneAction(action *ActionRecord) *ActionRecord {
	if action == nil {
		return nil
	}
	copy := *action
	return &copy
}
