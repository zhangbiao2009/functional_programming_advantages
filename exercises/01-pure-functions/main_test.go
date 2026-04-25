package main

import "testing"

func TestCalculateAndCharge_Success(t *testing.T) {
	db := &fakeDB{users: map[string]*User{
		"u1": {ID: "u1", Email: "a@b.com", Balance: 5000},
	}}
	mailer := &fakeMailer{}

	if err := CalculateAndCharge(db, mailer, "u1", 1500); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 1500 + 2% fee = 1530
	if got := db.users["u1"].Balance; got != 5000-1530 {
		t.Errorf("balance = %.2f, want %.2f", got, 5000.0-1530)
	}
	if len(mailer.sent) != 1 {
		t.Errorf("expected 1 email, got %d", len(mailer.sent))
	}
}

func TestCalculateAndCharge_InsufficientFunds(t *testing.T) {
	db := &fakeDB{users: map[string]*User{
		"u1": {ID: "u1", Email: "a@b.com", Balance: 100},
	}}
	if err := CalculateAndCharge(db, &fakeMailer{}, "u1", 500); err == nil {
		t.Fatal("expected error, got nil")
	}
}
