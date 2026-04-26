package main

import (
	"testing"
	"time"
)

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
	if !a.ActivatedAt.Equal(now) {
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
