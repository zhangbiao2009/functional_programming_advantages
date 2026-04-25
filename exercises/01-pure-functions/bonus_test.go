package main

import "testing"

// Bonus tests: these document the *target* design after refactoring.
//
// You should be able to test the core business rule WITHOUT any fake DB
// or fake mailer. Your refactored code should expose a pure function
// with this signature:
//
//   func CalculateCharge(user User, amount float64) (newBalance, fee float64, err error)
//
// Once that exists, all of the tests below should pass. They cover edge
// cases that would be a pain to test through the I/O-heavy version.

// Uncomment these tests after extracting the pure CalculateCharge function.

/*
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
	u := User{Balance: 1020}
	newBal, _, err := CalculateCharge(u, 1000) // 1000 + 2% = 1020
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newBal != 0 {
		t.Errorf("newBal = %.2f, want 0", newBal)
	}
}

func TestCalculateCharge_OneCentShort(t *testing.T) {
	u := User{Balance: 1019.99}
	if _, _, err := CalculateCharge(u, 1000); err == nil {
		t.Error("expected insufficient-funds error")
	}
}
*/

func TestBonusTestsAreEnabled(t *testing.T) {
	t.Skip("Refactor main.go to expose a pure CalculateCharge function, then uncomment the tests above.")
}
