package main

import (
	"errors"
	"fmt"
)

// --- "Infrastructure" (simulated) ---

type User struct {
	ID      string
	Email   string
	Balance float64
	IsVIP   bool
}

type fakeDB struct{ users map[string]*User }

func (db *fakeDB) GetUser(id string) (*User, error) {
	u, ok := db.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return u, nil
}

func (db *fakeDB) Save(u *User) error {
	db.users[u.ID] = u
	return nil
}

type fakeMailer struct{ sent []string }

func (m *fakeMailer) Send(to, subject string) {
	m.sent = append(m.sent, to+":"+subject)
}

// --- The problem ---
//
// CalculateAndCharge mixes three concerns into one function:
//   1. Reading from the DB
//   2. Computing the fee and new balance (the *real* business rule)
//   3. Writing to the DB and sending an email
//
// As a result, you cannot test the business rule without a fake DB and a
// fake mailer. Every new edge case (VIP discount, large-amount fee tiers,
// minimum balance) requires touching this 30-line god-function.
//
// EXERCISE:
//   Extract a *pure* function that takes a User + amount and returns the
//   new balance and the fee. Keep CalculateAndCharge as a thin shell
//   that does I/O + calls the pure function. The bonus_test.go file
//   shows exactly what the pure function's signature should look like.

func CalculateAndCharge(db *fakeDB, mailer *fakeMailer, userID string, amount float64) error {
	u, err := db.GetUser(userID)
	if err != nil {
		return err
	}

	newBalance, fee, err := CalculateCharge(*u, amount)
	if err != nil {
		return err
	}
	u.Balance = newBalance

	if err := db.Save(u); err != nil {
		return err
	}
	mailer.Send(u.Email, fmt.Sprintf("Charged %.2f (fee %.2f)", amount, fee))
	return nil
}

func CalculateCharge(u User, amount float64) (newBalance float64, fee float64, err error) {
	if !u.IsVIP && amount > 1000 {
		fee = amount * 0.02
	}
	total := amount + fee
	if u.Balance < total {
		return 0, 0, errors.New("insufficient funds")
	}
	newBalance = u.Balance - total

	return newBalance, fee, nil
}

func main() {
	db := &fakeDB{users: map[string]*User{
		"u1": {ID: "u1", Email: "alice@example.com", Balance: 5000, IsVIP: false},
	}}
	mailer := &fakeMailer{}

	if err := CalculateAndCharge(db, mailer, "u1", 1500); err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Printf("New balance: %.2f\n", db.users["u1"].Balance)
	fmt.Printf("Emails sent: %v\n", mailer.sent)
}
