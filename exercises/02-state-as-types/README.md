# Exercise 02 — State as Types

**Concept:** [§2.3 Making Illegal States Unrepresentable](../../functional_vs_imperative_programming.md#23-making-illegal-states-unrepresentable), [§6.1 State as Types](../../functional_vs_imperative_programming.md#61-state-as-types-algebraic-data-types-in-go)

## The problem

`Document` has a single struct with a `Status int` discriminator and many "sometimes-valid" fields:

- `PublishedAt`, `PublishURL` — only meaningful when published
- `ArchivedAt`, `ArchiveReason` — only meaningful when archived

Three things are wrong:

1. **Ghost fields.** A draft has zeroed-out `PublishURL`. A published doc has a zero `ArchivedAt`. There's no compiler help to know which fields are "live" in which state.
2. **Defensive code.** Every operation starts with `if d.Status != X { return error }`. Forget that check once → bug ships.
3. **`Render` is silently broken.** It reads `PublishURL` regardless of state. For drafts, it prints empty. For archived docs, it prints stale data.

## Your task

Refactor to **three distinct types**:

```go
type Draft     struct { /* fields valid in Draft only */ }
type Published struct { /* fields valid in Published only */ }
type Archived  struct { /* fields valid in Archived only */ }
```

Move the operations onto the type they belong to:

- `Edit` → method on `Draft` only (returns a new `Draft`)
- `Publish` → method on `Draft` only (returns `Published`)
- `Archive` → method on `Published` only (returns `Archived`)

That way, **misuse becomes a compile error**, not a runtime error.

## Acceptance criteria

```bash
go test ./...
go run .
```

After refactoring:

- The bonus tests in `bonus_test.go` (uncomment them) compile and pass.
- Try writing `var p Published; p.Edit("x")` somewhere — it must **fail to compile**.
- The original `main_test.go` may need to be deleted or updated, since the API has changed. That's OK — write new tests against the new types.

## Hints

<details>
<summary>Hint 1 — embedded common fields</summary>

If `ID`, `Title`, `Body` are shared, embed a small `core` struct:

```go
type docCore struct{ ID, Title, Body string }

type Draft     struct { docCore }
type Published struct { docCore; URL string; At time.Time }
type Archived  struct { docCore; Reason string; At time.Time }
```
</details>

<details>
<summary>Hint 2 — transitions return new values</summary>

```go
func (d Draft) Publish(url string) Published {
    return Published{docCore: d.docCore, URL: url, At: time.Now()}
}
```

Notice: no error needed. The transition is a *total function* — given a valid `Draft`, you always get a valid `Published`.
</details>

## Reflection questions

1. How many lines of `if d.Status != X` defensive code did you delete?
2. Could you accidentally publish an already-published doc in your new design? Why or why not?
3. What would adding a fourth state (e.g., `UnderReview`) look like in each design? Which one localizes the change better?
