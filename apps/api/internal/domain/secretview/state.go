package secretview

import (
	"fmt"
	"time"
)

type State string

const (
	StateCreated  State = "created"
	StateApproved State = "approved"
	StateConsumed State = "consumed"
	StateExpired  State = "expired"
	StateRevoked  State = "revoked"
)

type Event string

const (
	EventApprove Event = "approve"
	EventConsume Event = "consume"
	EventExpire  Event = "expire"
	EventRevoke  Event = "revoke"
)

var transitions = map[State]map[Event]State{
	StateCreated: {
		EventApprove: StateApproved,
	},
	StateApproved: {
		EventConsume: StateConsumed,
		EventExpire:  StateExpired,
		EventRevoke:  StateRevoked,
	},
}

func Apply(current State, event Event) (State, error) {
	next, ok := transitions[current][event]
	if !ok {
		return "", fmt.Errorf("invalid secret view transition: %s via %s", current, event)
	}
	return next, nil
}

func CanConsume(state State, now time.Time, expiresAt time.Time) error {
	if state != StateApproved {
		return fmt.Errorf("secret view is not approved: %s", state)
	}
	if !now.Before(expiresAt) {
		return fmt.Errorf("secret view expired at %s", expiresAt.UTC().Format(time.RFC3339))
	}
	return nil
}

func IsTerminal(state State) bool {
	switch state {
	case StateConsumed, StateExpired, StateRevoked:
		return true
	default:
		return false
	}
}
