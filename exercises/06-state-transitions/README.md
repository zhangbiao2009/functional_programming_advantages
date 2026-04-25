# Exercise 06 — Disciplined State Transitions

**Concept:** [§6.3 State Transitions](../../functional_vs_imperative_programming.md#63-state-transitions), [§2.3 Illegal States](../../functional_vs_imperative_programming.md#23-making-illegal-states-unrepresentable)

## The problem

`Activate(u *User, code string)` is one line: `u.Active = true`. It ignores:

- Whether the user is **banned**.
- Whether the email is even valid.
- Whether the supplied code matches.
- Whether the code has **expired**.
- Setting `ActivatedAt`, `InitialBalance` atomically.

And the function has **no error return**, so callers cannot detect failure.

## Your task

Refactor to a real state transition:

```go
type InactiveUser struct {
    ID, Email, ActivationCode string
    CodeExpiresAt             time.Time
    Banned                    bool
}

type ActiveUser struct {
    ID, Email      string
    InitialBalance float64
    ActivatedAt    time.Time
}

func Activate(u InactiveUser, code string, now time.Time) (ActiveUser, error)
```

Notice four FP-flavored choices:

1. **Inputs are values, not pointers.** No mutation of caller's state.
2. **Output is a new type.** Activated users have a different type from inactive ones, so misuse is a compile error.
3. **`now` is injected.** No `time.Now()` inside, which makes the function pure and testable.
4. **All preconditions checked, then atomic construction.** No half-updated user.

## Acceptance criteria

```bash
go test ./...
```

- All bonus tests pass after uncommenting.
- `Activate` returns errors for: banned, bad email, wrong code, expired code.
- `Activate` returns a fully-populated `ActiveUser` for the happy path.
- The original `Activate(*User, string)` can be deleted (or kept as a wrapper if you prefer).

## Hints

<details>
<summary>Hint — implementation</summary>

```go
func Activate(u InactiveUser, code string, now time.Time) (ActiveUser, error) {
    if u.Banned {
        return ActiveUser{}, errors.New("user is banned")
    }
    if !strings.Contains(u.Email, "@") {
        return ActiveUser{}, errors.New("invalid email")
    }
    if code != u.ActivationCode {
        return ActiveUser{}, errors.New("invalid code")
    }
    if now.After(u.CodeExpiresAt) {
        return ActiveUser{}, errors.New("code expired")
    }
    return ActiveUser{
        ID: u.ID, Email: u.Email,
        InitialBalance: 0,
        ActivatedAt:    now,
    }, nil
}
```
</details>

## Reflection

- Could you call `Activate` twice on the same user in the new design? (No — the second call needs an `InactiveUser`, but you only have an `ActiveUser`.)
- Where should the database write happen? **After** `Activate` succeeds — keep the decision pure, push the I/O out (see also Exercise 03 and §2.4).
- How is this different from "just write better validation"? It moves preconditions into the **type system** and the function signature, so they can't be skipped.
