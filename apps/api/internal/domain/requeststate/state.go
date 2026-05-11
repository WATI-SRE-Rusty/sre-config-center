package requeststate

import "fmt"

type State string

const (
	StateDraft           State = "draft"
	StatePendingApproval State = "pending_approval"
	StateApproved        State = "approved"
	StateExecuting       State = "executing"
	StateConflicted      State = "conflicted"
	StateFailed          State = "failed"
	StateCompleted       State = "completed"
	StateFinalizeFailed  State = "finalize_failed"
	StateCancelled       State = "cancelled"
	StateRejected        State = "rejected"
	StateExpired         State = "expired"
)

type Event string

const (
	EventSubmitForApproval Event = "submit_for_approval"
	EventDirectApprove     Event = "direct_approve"
	EventApprove           Event = "approve"
	EventReject            Event = "reject"
	EventExpire            Event = "expire"
	EventStartExecution    Event = "start_execution"
	EventComplete          Event = "complete"
	EventConflict          Event = "conflict"
	EventFail              Event = "fail"
	EventFinalizeFail      Event = "finalize_fail"
	EventReloadDraft       Event = "reload_draft"
	EventPrepareRetry      Event = "prepare_retry"
	EventCancel            Event = "cancel"
)

var transitions = map[State]map[Event]State{
	StateDraft: {
		EventSubmitForApproval: StatePendingApproval,
		EventDirectApprove:     StateApproved,
		EventCancel:            StateCancelled,
	},
	StatePendingApproval: {
		EventApprove: StateApproved,
		EventReject:  StateRejected,
		EventExpire:  StateExpired,
		EventCancel:  StateCancelled,
	},
	StateApproved: {
		EventStartExecution: StateExecuting,
	},
	StateExecuting: {
		EventComplete:     StateCompleted,
		EventConflict:     StateConflicted,
		EventFail:         StateFailed,
		EventFinalizeFail: StateFinalizeFailed,
	},
	StateConflicted: {
		EventReloadDraft: StateDraft,
	},
	StateFailed: {
		EventPrepareRetry: StateDraft,
	},
}

func Apply(current State, event Event) (State, error) {
	next, ok := transitions[current][event]
	if !ok {
		return "", fmt.Errorf("invalid request transition: %s via %s", current, event)
	}
	return next, nil
}

func CanTransition(from State, to State) bool {
	for _, next := range transitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

func IsTerminal(state State) bool {
	switch state {
	case StateCompleted, StateRejected, StateExpired, StateCancelled:
		return true
	default:
		return false
	}
}

func RequiresOperatorResolution(state State) bool {
	return state == StateFinalizeFailed
}
