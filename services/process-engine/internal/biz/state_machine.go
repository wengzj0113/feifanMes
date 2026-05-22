package biz

type ProcessStatus int8

const (
	StatusReady  ProcessStatus = 0
	StatusRunning ProcessStatus = 1
	StatusDone   ProcessStatus = 2
	StatusNG     ProcessStatus = 3
	StatusRework ProcessStatus = 4
)

var validTransitions = map[ProcessStatus][]ProcessStatus{
	StatusReady:  {StatusRunning},
	StatusRunning: {StatusDone, StatusNG},
	StatusNG:     {StatusRework},
	StatusRework: {StatusRunning, StatusNG},
	StatusDone:   {},
}

func (s ProcessStatus) IsValidTransition(to ProcessStatus) bool {
	for _, allowed := range validTransitions[s] {
		if allowed == to {
			return true
		}
	}
	return false
}

func (s ProcessStatus) String() string {
	switch s {
	case StatusReady:
		return "READY"
	case StatusRunning:
		return "RUNNING"
	case StatusDone:
		return "DONE"
	case StatusNG:
		return "NG"
	case StatusRework:
		return "REWORK"
	default:
		return "UNKNOWN"
	}
}
