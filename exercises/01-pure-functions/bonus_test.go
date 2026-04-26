package main

import "testing"

// Bonus tests: these document the *target* design after refactoring.
// They test the core business rule WITHOUT any fake DB or fake mailer.

func TestCalculateCharge_VIPNoFee(t *testing.T) {
	u := User{Balance: 5000, IsVIP: true}
	newBal, fee, err := CalculateCharge(u, 2000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fee != 0 {
		t.Errorf("VIP should not pay fee, got %.2f", fee)
	}
	if newBal != 3000 {
		t.Errorf("newBal = %.2f, want 3000", newBal)
	}
}

func TestCalculateCharge_SmallAmountNoFee(t *testing.T) {
	u := User{Balance: 5000}
	_, fee, err := CalculateCharge(u, 500)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fee != 0 {
		t.Errorf("amount <= 1000 should be fee-free, got %.2f", fee)
	}
}

func TestCalculateCharge_ExactBalance(t *testing.T) {
	// Edge case: balance exactly equals total. Should succeed.
	// Fee threshold is amount > 1000, so use 1001 to trigger the 2% fee.
	u := User{Balance: 1021.02}
	newBal, _, err := CalculateCharge(u, 1001) // 1001 + 2% = 1021.02
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newBal != 0 {
		t.Errorf("newBal = %.2f, want 0", newBal)
	}
}

func TestCalculateCharge_OneCentShort(t *testing.T) {
	u := User{Balance: 1021.01}
	if _, _, err := CalculateCharge(u, 1001); err == nil {
		t.Error("expected insufficient-funds error")
	}
}
