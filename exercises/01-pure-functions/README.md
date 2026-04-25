# Exercise 01 — Extract a Pure Function

**Concept:** [§2.1 Pure Functions](../../functional_vs_imperative_programming.md#21-pure-functions), [§6.4 Functional Core, Imperative Shell](../../functional_vs_imperative_programming.md#64-functional-core-imperative-shell)

## The problem

`CalculateAndCharge` does three different jobs in one function:

1. Reads a user from the DB
2. Computes a fee and a new balance (real business logic)
3. Writes the user back to the DB and sends an email

Try writing a unit test for "VIP users pay no fee even on large amounts." You'll find yourself constructing a fake DB and a fake mailer just to verify a 2-line rule. That friction is the smell.

## Your task

1. **Extract** a pure function `CalculateCharge(user User, amount float64) (newBalance, fee float64, err error)` that contains *only* the business rule — no DB, no mailer.
2. **Rewrite** `CalculateAndCharge` so it:
   - reads the user (impure)
   - calls `CalculateCharge` (pure)
   - persists the result and sends the email (impure)
3. Open [`bonus_test.go`](./bonus_test.go) and uncomment the 4 tests. They should all pass without touching the DB or mailer.

## Acceptance criteria

```bash
go test ./...
```

- All tests in `main_test.go` keep passing.
- All tests in `bonus_test.go` pass after you uncomment them.
- The pure function does not import or reference `fakeDB` or `fakeMailer`.

## Hints (peek if stuck)

<details>
<summary>Hint 1 — pure function signature</summary>

```go
func CalculateCharge(user User, amount float64) (newBalance, fee float64, err error) {
    fee = 0
    if !user.IsVIP && amount > 1000 {
        fee = amount * 0.02
    }
    total := amount + fee
    if user.Balance < total {
        return 0, 0, errors.New("insufficient funds")
    }
    return user.Balance - total, fee, nil
}
```
</details>

<details>
<summary>Hint 2 — refactored shell</summary>

```go
func CalculateAndCharge(db *fakeDB, mailer *fakeMailer, userID string, amount float64) error {
    u, err := db.GetUser(userID)           // impure
    if err != nil {
        return err
    }
    newBal, fee, err := CalculateCharge(*u, amount)  // pure
    if err != nil {
        return err
    }
    u.Balance = newBal
    if err := db.Save(u); err != nil {     // impure
        return err
    }
    mailer.Send(u.Email, fmt.Sprintf("Charged %.2f (fee %.2f)", amount, fee))
    return nil
}
```
</details>

## What did you learn?

- The pure function takes ~50 ms to test and covers many edge cases. The original required setup, teardown, and only let you test through the side effects.
- New rules (different fee tiers, minimum balances) plug into the pure function without ever touching I/O code.
