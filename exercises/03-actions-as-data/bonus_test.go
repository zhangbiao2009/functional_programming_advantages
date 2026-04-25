package main

import "testing"

// Bonus tests: target design after refactoring.
//
// Action is an interface implemented by typed action structs:
//
//   type Action interface{ isAction() }
//
//   type ApplyDiscountAction struct{ OrderID string; NewTotal float64 }
//   type SaveCouponAction    struct{ UserID, Code string }
//   type SendEmailAction     struct{ To, Subject string }
//
//   func DecidePromotions(o Order) []Action  // pure
//   func Execute(actions []Action, db *fakeDB, mailer *fakeMailer)
//
// Then ApplyPromotions becomes: Execute(DecidePromotions(o), db, mailer).

// Uncomment after refactoring.

/*
func TestDecidePromotions_DryRun(t *testing.T) {
	// We can preview what would happen without ANY infrastructure.
	actions := DecidePromotions(Order{ID: "o1", UserID: "u1", Email: "a@b.com", Total: 600, IsFirst: true})

	if len(actions) == 0 {
		t.Fatal("expected actions, got none")
	}

	// Count how many of each kind
	var discounts, coupons, emails int
	for _, a := range actions {
		switch a.(type) {
		case ApplyDiscountAction:
			discounts++
		case SaveCouponAction:
			coupons++
		case SendEmailAction:
			emails++
		}
	}
	if discounts != 1 || coupons != 1 || emails != 3 {
		t.Errorf("got d=%d c=%d e=%d, want 1/1/3", discounts, coupons, emails)
	}
}

func TestDecidePromotions_NoSideEffects(t *testing.T) {
	// Pure: calling it twice with same input gives same output.
	o := Order{ID: "o1", UserID: "u1", Email: "x", Total: 200, IsFirst: false}
	a1 := DecidePromotions(o)
	a2 := DecidePromotions(o)
	if len(a1) != len(a2) {
		t.Errorf("non-deterministic: %d vs %d actions", len(a1), len(a2))
	}
}
*/

func TestBonusReady(t *testing.T) {
	t.Skip("Introduce Action types + DecidePromotions + Execute, then uncomment bonus tests.")
}
