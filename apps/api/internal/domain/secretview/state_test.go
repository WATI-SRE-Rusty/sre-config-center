package secretview

import (
	"testing"
	"time"
)

func TestApplyValidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
		want    State
	}{
		{"approve created", StateCreated, EventApprove, StateApproved},
		{"consume approved", StateApproved, EventConsume, StateConsumed},
		{"expire approved", StateApproved, EventExpire, StateExpired},
		{"revoke approved", StateApproved, EventRevoke, StateRevoked},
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

func TestApplyRejectsReplayAndInvalidTransitions(t *testing.T) {
	tests := []struct {
		name    string
		current State
		event   Event
	}{
		{"created cannot consume", StateCreated, EventConsume},
		{"consumed cannot consume again", StateConsumed, EventConsume},
		{"expired cannot consume", StateExpired, EventConsume},
		{"revoked cannot approve", StateRevoked, EventApprove},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := Apply(tt.current, tt.event); err == nil {
				t.Fatalf("Apply() = %q, expected error", got)
			}
		})
	}
}

func TestCanConsume(t *testing.T) {
	now := time.Date(2026, 5, 8, 10, 0, 0, 0, time.UTC)
	expiresAt := now.Add(time.Minute)

	if err := CanConsume(StateApproved, now, expiresAt); err != nil {
		t.Fatalf("approved unexpired view should consume: %v", err)
	}
	if err := CanConsume(StateConsumed, now, expiresAt); err == nil {
		t.Fatalf("consumed view should not consume again")
	}
	if err := CanConsume(StateApproved, expiresAt, expiresAt); err == nil {
		t.Fatalf("expired view should not consume")
	}
}

func TestTerminalStates(t *testing.T) {
	for _, state := range []State{StateConsumed, StateExpired, StateRevoked} {
		if !IsTerminal(state) {
			t.Fatalf("%q should be terminal", state)
		}
	}
	if IsTerminal(StateApproved) {
		t.Fatalf("approved should not be terminal")
	}
}
