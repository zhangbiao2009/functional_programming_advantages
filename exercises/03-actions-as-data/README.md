# Exercise 03 — Turn Actions Into Data

**Concept:** [§2.4 Separation of Decision and Execution](../../functional_vs_imperative_programming.md#24-separation-of-decision-and-execution)

## The problem

`ApplyPromotions` makes business decisions and executes side effects in the same function. As a result you cannot:

- **Preview** the planned promotions before applying them (dry-run mode).
- **Log/audit** what happened — the side effects happen as decisions are made, with no central record.
- **Test rules** without standing up a fake DB and fake mailer.
- **Wrap in a transaction** — by the time you know rule 3 fires, rule 1 has already written.

## Your task

Split into two layers:

1. **Decision (pure)**: `DecidePromotions(o Order) []Action` — returns a list of actions to execute. No side effects.
2. **Execution (impure)**: `Execute(actions []Action, db *fakeDB, mailer *fakeMailer)` — interprets the action list.

Define `Action` as a sealed interface and one struct per action kind:

```go
type Action interface{ isAction() }

type ApplyDiscountAction struct{ OrderID string; NewTotal float64 }
type SaveCouponAction    struct{ UserID, Code string }
type SendEmailAction     struct{ To, Subject string }

func (ApplyDiscountAction) isAction() {}
func (SaveCouponAction)    isAction() {}
func (SendEmailAction)     isAction() {}
```

## Acceptance criteria

```bash
go test ./...
```

- `main_test.go` keeps passing (rewrite `ApplyPromotions` to call `Execute(DecidePromotions(o), db, mailer)`).
- Bonus tests pass after uncommenting.
- `DecidePromotions` is **pure**: no DB, no mailer, no globals.

## Bonus mini-features (try these)

After refactoring, these become trivial to add:

1. **Dry run**: print all actions instead of executing them.
   ```go
   for _, a := range DecidePromotions(o) {
       fmt.Printf("would execute: %T %+v\n", a, a)
   }
   ```
2. **Audit log**: write every action list to a JSON file before executing.
3. **Reordering**: emit emails *after* DB writes by sorting actions, with no change to the decision logic.

## Reflection

- How many lines of test setup did you save?
- If a new rule "give 5% extra discount on Tuesdays" is added, where does it go? Does it touch the executor?
- Could you now run promotion logic on millions of historical orders to see what *would* have happened, without sending any emails? Yes — that's the dry-run capability.
