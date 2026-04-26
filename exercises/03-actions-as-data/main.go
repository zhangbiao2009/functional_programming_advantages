package main

import (
	"fmt"
)

// --- Simulated infrastructure ---

type Order struct {
	ID      string
	UserID  string
	Email   string
	Total   float64
	IsFirst bool // first-time customer?
}

type fakeDB struct {
	saved []string // log of saved entities
}

func (db *fakeDB) SaveCoupon(userID, code string) {
	db.saved = append(db.saved, "coupon:"+userID+":"+code)
}
func (db *fakeDB) UpdateOrderTotal(id string, t float64) {
	db.saved = append(db.saved, fmt.Sprintf("order:%s:%.2f", id, t))
}

type fakeMailer struct{ sent []string }

func (m *fakeMailer) Send(to, subject string) { m.sent = append(m.sent, to+":"+subject) }

// --- The problem ---
//
// ApplyPromotions has tangled decision logic with side effects:
//
//   1. Decides which promotions apply
//   2. Mutates db
//   3. Sends emails
//
// You can't:
//   - log the planned promotions before executing
//   - implement a "dry run" mode
//   - test the rules without a fake DB and fake mailer
//   - audit "why did user X get coupon Y?" after the fact
//
// EXERCISE:
//   Refactor so the decision phase returns a []Action (a script) and
//   a separate Execute(actions) does the I/O. The bonus tests show
//   what the Action types should look like.

func ApplyPromotions(o Order, db *fakeDB, mailer *fakeMailer) {
	// Rule 1: Orders over $100 get 10% off.
	if o.Total > 100 {
		o.Total = o.Total * 0.9
		db.UpdateOrderTotal(o.ID, o.Total)
		mailer.Send(o.Email, "10% loyalty discount applied")
	}

	// Rule 2: First-time customers get a $5 coupon.
	if o.IsFirst {
		db.SaveCoupon(o.UserID, "WELCOME5")
		mailer.Send(o.Email, "Welcome — here's a $5 coupon")
	}

	// Rule 3: Big spenders (>$500 even after discount) get a thank-you email.
	if o.Total > 500 {
		mailer.Send(o.Email, "Thanks for being a top customer!")
	}
}

type Action interface {
	isAction()
}

type ApplyDiscountAction struct {
	OrderID  string
	NewTotal float64
}

func (a ApplyDiscountAction) isAction() {}

type SendEmailAction struct{ To, Subject string }

func (a SendEmailAction) isAction() {}

type SaveCouponAction struct{ UserID, Code string }

func (a SaveCouponAction) isAction() {}

func DecidePromotions(o Order) []Action {
	var actions []Action
	if o.Total > 100 {
		actions = append(actions, ApplyDiscountAction{OrderID: o.ID, NewTotal: o.Total * 0.9})
		actions = append(actions, SendEmailAction{To: o.Email, Subject: "10% loyalty discount applied"})
	}
	if o.IsFirst {
		actions = append(actions, SaveCouponAction{UserID: o.UserID, Code: "WELCOME5"})
		actions = append(actions, SendEmailAction{To: o.Email, Subject: "Welcome — here's a $5 coupon"})
	}
	if o.Total > 500 {
		actions = append(actions, SendEmailAction{To: o.Email, Subject: "Thanks for being a top customer!"})
	}

	return actions
}

// interpreter — needs the whole environment, ONCE
func Execute(actions []Action, db *fakeDB, mailer *fakeMailer) {
	for _, a := range actions {
		switch a := a.(type) {
		case ApplyDiscountAction:
			db.UpdateOrderTotal(a.OrderID, a.NewTotal)
		case SaveCouponAction:
			db.SaveCoupon(a.UserID, a.Code)
		case SendEmailAction:
			mailer.Send(a.To, a.Subject)
		}
	}
}

func main() {
	db := &fakeDB{}
	mailer := &fakeMailer{}
	actions := DecidePromotions(Order{ID: "o1", UserID: "u1", Email: "a@b.com", Total: 600, IsFirst: true})
	Execute(actions, db, mailer)
	fmt.Println("DB writes:", db.saved)
	fmt.Println("Emails:", mailer.sent)
}

/*
func main() {
	db := &fakeDB{}
	mailer := &fakeMailer{}
	ApplyPromotions(Order{ID: "o1", UserID: "u1", Email: "a@b.com", Total: 600, IsFirst: true}, db, mailer)
	fmt.Println("DB writes:", db.saved)
	fmt.Println("Emails:", mailer.sent)
}
*/
