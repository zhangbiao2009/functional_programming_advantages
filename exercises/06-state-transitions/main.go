package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Activate transitions an InactiveUser to an ActiveUser if all
// preconditions hold. It is a pure function — no I/O, and `now` is
// injected so expiry is testable.
type InactiveUser struct {
	ID             string
	Email          string
	ActivationCode string
	CodeExpiresAt  time.Time
	Banned         bool
}

type ActiveUser struct {
	ID             string
	Email          string
	InitialBalance float64
	ActivatedAt    time.Time
}

func Activate(u InactiveUser, code string, now time.Time) (ActiveUser, error) {
	if u.Banned {
		return ActiveUser{}, errors.New("user is banned")
	}
	if !strings.Contains(u.Email, "@") {
		return ActiveUser{}, errors.New("invalid email")
	}
	if code != u.ActivationCode {
		return ActiveUser{}, errors.New("invalid activation code")
	}
	if now.After(u.CodeExpiresAt) {
		return ActiveUser{}, errors.New("activation code expired")
	}
	return ActiveUser{
		ID:             u.ID,
		Email:          u.Email,
		InitialBalance: 0,
		ActivatedAt:    now,
	}, nil
}

func main() {
	u := InactiveUser{
		ID:             "u1",
		Email:          "alice@example.com",
		ActivationCode: "ABC123",
		CodeExpiresAt:  time.Now().Add(24 * time.Hour),
	}
	if a, err := Activate(u, "WRONG_CODE", time.Now()); err != nil {
		fmt.Printf("activation failed as expected: %v\n", err)
	} else {
		fmt.Printf("unexpected success: %+v\n", a)
	}
}
