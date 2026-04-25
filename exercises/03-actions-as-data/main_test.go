package main

import "testing"

func TestApplyPromotions_BigFirstTimeOrder(t *testing.T) {
	db := &fakeDB{}
	mailer := &fakeMailer{}
	ApplyPromotions(Order{ID: "o1", UserID: "u1", Email: "a@b.com", Total: 600, IsFirst: true}, db, mailer)

	// 600 * 0.9 = 540, then > 500 also triggers thank-you mail
	if len(mailer.sent) != 3 {
		t.Errorf("expected 3 emails, got %d: %v", len(mailer.sent), mailer.sent)
	}
}

func TestApplyPromotions_SmallReturningOrder(t *testing.T) {
	db := &fakeDB{}
	mailer := &fakeMailer{}
	ApplyPromotions(Order{ID: "o2", Email: "a@b.com", Total: 50, IsFirst: false}, db, mailer)

	if len(mailer.sent) != 0 {
		t.Errorf("expected no emails, got %v", mailer.sent)
	}
}
