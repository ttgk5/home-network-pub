package dashboard

import (
	"errors"
	"strings"
	"time"
)

type Status string

const (
	StatusNormal   Status = "NORMAL"
	StatusDegraded Status = "DEGRADED"
	StatusDown     Status = "DOWN"
	StatusUnknown  Status = "UNKNOWN"
)

type WanTarget string

const (
	WanISPA WanTarget = "isp-a"
	WanISPB WanTarget = "isp-b"
)

var (
	ErrUnsupportedTarget   = errors.New("unsupported WAN target")
	ErrSelectorUnavailable = errors.New("WAN selector refused the requested target")
	ErrProductionDisabled  = errors.New("production provider is disabled in the public demo")
)

func (t WanTarget) Label() string {
	switch t {
	case WanISPA:
		return "ISP-A"
	case WanISPB:
		return "ISP-B"
	default:
		return "Unknown"
	}
}

func ParseWanTarget(raw string) (WanTarget, error) {
	switch WanTarget(strings.ToLower(strings.TrimSpace(raw))) {
	case WanISPA:
		return WanISPA, nil
	case WanISPB:
		return WanISPB, nil
	default:
		return "", ErrUnsupportedTarget
	}
}

type ActionRecord struct {
	Target     WanTarget `json:"target"`
	TargetName string    `json:"targetName"`
	Result     string    `json:"result"`
	Message    string    `json:"message"`
	OccurredAt time.Time `json:"occurredAt"`
}

type SelectorSnapshot struct {
	Active     WanTarget     `json:"activeWan"`
	Provider   string        `json:"provider"`
	Demo       bool          `json:"demo"`
	LastAction *ActionRecord `json:"lastAction,omitempty"`
}

type WanStatus struct {
	ID     WanTarget `json:"id"`
	Name   string    `json:"name"`
	Role   string    `json:"role"`
	Status Status    `json:"status"`
	Active bool      `json:"active"`
	Detail string    `json:"detail"`
}

type ServiceStatus struct {
	Name   string `json:"name"`
	Role   string `json:"role"`
	Status Status `json:"status"`
	Detail string `json:"detail"`
}

type DashboardState struct {
	GeneratedAt   time.Time       `json:"generatedAt"`
	Mode          string          `json:"mode"`
	Scenario      string          `json:"scenario"`
	Provider      string          `json:"provider"`
	ActiveWAN     WanTarget       `json:"activeWan"`
	Wans          []WanStatus     `json:"wans"`
	Services      []ServiceStatus `json:"services"`
	LastAction    *ActionRecord   `json:"lastAction,omitempty"`
	SafetyMessage string          `json:"safetyMessage"`
}
