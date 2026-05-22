package biz

import "testing"

func TestProcessStatus_String(t *testing.T) {
	tests := []struct {
		status ProcessStatus
		want   string
	}{
		{StatusReady, "READY"},
		{StatusRunning, "RUNNING"},
		{StatusDone, "DONE"},
		{StatusNG, "NG"},
		{StatusRework, "REWORK"},
		{ProcessStatus(99), "UNKNOWN"},
		{ProcessStatus(-1), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.status.String()
			if got != tt.want {
				t.Errorf("ProcessStatus(%d).String() = %q, want %q", tt.status, got, tt.want)
			}
		})
	}
}

func TestProcessStatus_IsValidTransition(t *testing.T) {
	tests := []struct {
		name string
		from ProcessStatus
		to   ProcessStatus
		want bool
	}{
		// Valid transitions
		{"Ready -> Running", StatusReady, StatusRunning, true},
		{"Running -> Done", StatusRunning, StatusDone, true},
		{"Running -> NG", StatusRunning, StatusNG, true},
		{"NG -> Rework", StatusNG, StatusRework, true},
		{"Rework -> Running", StatusRework, StatusRunning, true},
		{"Rework -> NG", StatusRework, StatusNG, true},

		// Invalid transitions from Ready
		{"Ready -> Done", StatusReady, StatusDone, false},
		{"Ready -> NG", StatusReady, StatusNG, false},
		{"Ready -> Rework", StatusReady, StatusRework, false},
		{"Ready -> Ready", StatusReady, StatusReady, false},

		// Invalid transitions from Running
		{"Running -> Ready", StatusRunning, StatusReady, false},
		{"Running -> Rework", StatusRunning, StatusRework, false},
		{"Running -> Running", StatusRunning, StatusRunning, false},

		// Invalid transitions from Done
		{"Done -> Ready", StatusDone, StatusReady, false},
		{"Done -> Running", StatusDone, StatusRunning, false},
		{"Done -> NG", StatusDone, StatusNG, false},
		{"Done -> Rework", StatusDone, StatusRework, false},
		{"Done -> Done", StatusDone, StatusDone, false},

		// Invalid transitions from NG
		{"NG -> Ready", StatusNG, StatusReady, false},
		{"NG -> Running", StatusNG, StatusRunning, false},
		{"NG -> Done", StatusNG, StatusDone, false},
		{"NG -> NG", StatusNG, StatusNG, false},

		// Invalid transitions from Rework
		{"Rework -> Ready", StatusRework, StatusReady, false},
		{"Rework -> Done", StatusRework, StatusDone, false},
		{"Rework -> Rework", StatusRework, StatusRework, false},

		// Unknown status
		{"Unknown -> Ready", ProcessStatus(99), StatusReady, false},
		{"Ready -> Unknown", StatusReady, ProcessStatus(99), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.from.IsValidTransition(tt.to)
			if got != tt.want {
				t.Errorf("%s.IsValidTransition(%s) = %v, want %v",
					tt.from.String(), tt.to.String(), got, tt.want)
			}
		})
	}
}
