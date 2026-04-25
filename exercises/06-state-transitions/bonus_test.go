package main

import "testing"

// Bonus tests document the target API:
//
//   type InactiveUser struct {
//       ID, Email, ActivationCode string
//       CodeExpiresAt             time.Time
//       Banned                    bool
//   }
//
//   type ActiveUser struct {
//       ID, Email      string
//       InitialBalance float64
//       ActivatedAt    time.Time
//   }
//
//   func Activate(u InactiveUser, code string, now time.Time) (ActiveUser, error)
//
// Rules:
//   1. u.Banned                       -> error
//   2. u.Email empty / no "@"         -> error
//   3. code != u.ActivationCode       -> error
//   4. now.After(u.CodeExpiresAt)     -> error
//   5. all good                       -> ActiveUser{..., ActivatedAt: now, InitialBalance: 0}
//
// Notice: Activate takes an InactiveUser by VALUE, not pointer. It
// returns a new ActiveUser. There is no way to call Activate on an
// already-active user — the type doesn't have that method.

// Uncomment after refactoring.

/*
func TestActivate_HappyPath(t *testing.T) {
	now := time.Now()
	u := InactiveUser{
		ID: "u1", Email: "alice@x.com",
		ActivationCode: "ABC", CodeExpiresAt: now.Add(time.Hour),
	}
	a, err := Activate(u, "ABC", now)
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != "u1" || a.Email != "alice@x.com" {
		t.Errorf("active user = %+v", a)
	}
	if a.ActivatedAt != now {
		t.Errorf("ActivatedAt not set")
	}
}

func TestActivate_RejectsBanned(t *testing.T) {
	now := time.Now()
	u := InactiveUser{ID: "u1", Email: "x@y.com", ActivationCode: "ABC", CodeExpiresAt: now.Add(time.Hour), Banned: true}
	if _, err := Activate(u, "ABC", now); err == nil {
		t.Error("expected error for banned user")
	}
}

func TestActivate_RejectsBadEmail(t *testing.T) {
	now := time.Now()
	u := InactiveUser{ID: "u1", Email: "not-an-email", ActivationCode: "ABC", CodeExpiresAt: now.Add(time.Hour)}
	if _, err := Activate(u, "ABC", now); err == nil {
		t.Error("expected error for bad email")
	}
}

func TestActivate_RejectsWrongCode(t *testing.T) {
	now := time.Now()
	u := InactiveUser{ID: "u1", Email: "x@y.com", ActivationCode: "ABC", CodeExpiresAt: now.Add(time.Hour)}
	if _, err := Activate(u, "WRONG", now); err == nil {
		t.Error("expected error for wrong code")
	}
}

func TestActivate_RejectsExpired(t *testing.T) {
	now := time.Now()
	u := InactiveUser{ID: "u1", Email: "x@y.com", ActivationCode: "ABC", CodeExpiresAt: now.Add(-time.Hour)}
	if _, err := Activate(u, "ABC", now); err == nil {
		t.Error("expected error for expired code")
	}
}
*/

func TestBonusReady(t *testing.T) {
	t.Skip("Introduce InactiveUser/ActiveUser types and rewrite Activate, then uncomment bonus.")
}
