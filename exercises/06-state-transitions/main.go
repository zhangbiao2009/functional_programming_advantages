package main

import (
	"fmt"
	"strings"
	"time"
)

// --- The problem ---
//
// User has many fields. Activate is a single boolean flip:
//
//   func Activate(u *User) { u.Active = true }
//
// In the real world, "activating" a user is a transition with rules:
//
//   - Email must be present and look like an email
//   - Activation code must match what was issued
//   - Code must not be expired
//   - InitialBalance, ActivatedAt must be set atomically
//   - You should NOT be able to activate someone who is banned
//
// Right now those rules are scattered across the codebase. Half are
// missing. The function returns no error, so callers can't react to
// failure either.
//
// EXERCISE:
//   Refactor to a clean state transition: Inactive -> Active is a
//   *total* function once preconditions are checked. Use distinct types
//   so callers cannot pass an already-active user to Activate.

type User struct {
	ID             string
	Email          string
	Active         bool
	Banned         bool
	ActivationCode string
	CodeExpiresAt  time.Time
	InitialBalance float64
	ActivatedAt    time.Time
}

// Loose, error-prone version. Notice everything it gets wrong.
func Activate(u *User, code string) {
	u.Active = true
}

func main() {
	u := &User{
		ID:             "u1",
		Email:          "alice@example.com",
		ActivationCode: "ABC123",
		CodeExpiresAt:  time.Now().Add(24 * time.Hour),
	}
	Activate(u, "WRONG_CODE") // succeeds, despite wrong code
	fmt.Printf("user active: %v (BUG: should have failed validation)\n", u.Active)

	// Unused so it isn't dropped by `go vet`.
	_ = strings.Contains
}
