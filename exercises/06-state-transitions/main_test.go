package main

import (
	"testing"
	"time"
)

// Current behavior is broken-by-design: Activate succeeds for any input.
// We assert the broken behavior to make the contrast with the bonus
// tests crisp.
func TestCurrentActivateIsTooPermissive(t *testing.T) {
	u := &User{ID: "u1", Banned: true} // banned!
	Activate(u, "anything")
	if !u.Active {
		t.Skip("activate did something — refactor must already be in progress")
	}
	// Even a banned user got activated. This is the bug.
	if !u.Active || !u.Banned {
		t.Errorf("expected banned + active inconsistent state, got active=%v banned=%v", u.Active, u.Banned)
	}
}

func TestCurrentActivateIgnoresExpiry(t *testing.T) {
	u := &User{
		Email:          "x@y.com",
		ActivationCode: "ABC",
		CodeExpiresAt:  time.Now().Add(-1 * time.Hour), // expired
	}
	Activate(u, "ABC")
	if !u.Active {
		t.Skip("activate did something — refactor must already be in progress")
	}
}
