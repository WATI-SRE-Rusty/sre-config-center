package requeststate

import "testing"

func TestApplyValidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
		want    State
	}{
		{"submit for approval", StateDraft, EventSubmitForApproval, StatePendingApproval},
		{"direct approve draft", StateDraft, EventDirectApprove, StateApproved},
		{"approve pending", StatePendingApproval, EventApprove, StateApproved},
		{"reject pending", StatePendingApproval, EventReject, StateRejected},
		{"expire pending", StatePendingApproval, EventExpire, StateExpired},
		{"start execution", StateApproved, EventStartExecution, StateExecuting},
		{"complete execution", StateExecuting, EventComplete, StateCompleted},
		{"conflict execution", StateExecuting, EventConflict, StateConflicted},
		{"fail execution", StateExecuting, EventFail, StateFailed},
		{"finalize fail execution", StateExecuting, EventFinalizeFail, StateFinalizeFailed},
		{"reload conflict draft", StateConflicted, EventReloadDraft, StateDraft},
		{"retry failed draft", StateFailed, EventPrepareRetry, StateDraft},
		{"cancel draft", StateDraft, EventCancel, StateCancelled},
		{"cancel pending", StatePendingApproval, EventCancel, StateCancelled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Apply(tt.current, tt.event)
			if err != nil {
				t.Fatalf("Apply() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("Apply() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestApplyRejectsInvalidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
	}{
		{"completed cannot return to draft", StateCompleted, EventReloadDraft},
		{"rejected cannot approve", StateRejected, EventApprove},
		{"expired cannot start execution", StateExpired, EventStartExecution},
		{"cancelled cannot submit", StateCancelled, EventSubmitForApproval},
		{"finalize failed cannot complete normally", StateFinalizeFailed, EventComplete},
		{"draft cannot complete", StateDraft, EventComplete},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Apply(tt.current, tt.event); err == nil {
				t.Fatalf("Apply() = %q, expected error", got)
			}
		})
	}
}

func TestTerminalAndOperatorResolutionSemantics(t *testing.T) {
	for _, state := range []State{StateCompleted, StateRejected, StateExpired, StateCancelled} {
		if !IsTerminal(state) {
			t.Fatalf("%q should be terminal", state)
		}
		if RequiresOperatorResolution(state) {
			t.Fatalf("%q should not require operator resolution", state)
		}
	}

	if IsTerminal(StateFinalizeFailed) {
		t.Fatalf("finalize_failed must not be a normal terminal state")
	}
	if !RequiresOperatorResolution(StateFinalizeFailed) {
		t.Fatalf("finalize_failed must require operator resolution")
	}
}
