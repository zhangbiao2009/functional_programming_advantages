# Exercise 04 — Pipeline / Stream Processing

**Concept:** [§7 Pipeline / Stream Processing](../../functional_vs_imperative_programming.md#7-pipeline--stream-processing)

## The problem

`SeniorEngineerEmails` is a 4-level nested `for/if/append` loop. Each filter rule is fused into the loop body. Trying to reuse "active engineers" elsewhere means copy-pasting the inner conditions.

## Your task

1. Add generic helpers:

   ```go
   func Filter[T any](xs []T, pred func(T) bool) []T
   func Map[T, U any](xs []T, f func(T) U) []U
   ```

2. Extract each filter rule into a **named predicate**:

   ```go
   func IsActive(e Employee) bool                          { ... }
   func InDept(name string) func(Employee) bool            { ... }   // closure
   func StartedBefore(year int) func(Employee) bool        { ... }
   func EarnsAtLeast(amount float64) func(Employee) bool   { ... }
   ```

3. Extract the email transformation:

   ```go
   func ToEmail(e Employee) string { ... }
   ```

4. Rewrite `SeniorEngineerEmails` as a pipeline of `Filter` calls followed by `Map`.

## Acceptance criteria

```bash
go test ./...
```

- `main_test.go` passes unchanged.
- Bonus tests in `bonus_test.go` (uncomment) demonstrate that predicates are now reusable.
- The new `SeniorEngineerEmails` body is ≤ 6 lines and reads top-to-bottom as a description, not a loop.

## Hints

<details>
<summary>Hint 1 — Filter and Map</summary>

```go
func Filter[T any](xs []T, pred func(T) bool) []T {
    out := make([]T, 0, len(xs))
    for _, x := range xs {
        if pred(x) {
            out = append(out, x)
        }
    }
    return out
}

func Map[T, U any](xs []T, f func(T) U) []U {
    out := make([]U, len(xs))
    for i, x := range xs {
        out[i] = f(x)
    }
    return out
}
```
</details>

<details>
<summary>Hint 2 — closure predicate</summary>

```go
func InDept(name string) func(Employee) bool {
    return func(e Employee) bool { return e.Department == name }
}
```

`InDept("Engineering")` returns a function — that function is the predicate.
</details>

<details>
<summary>Hint 3 — final shape</summary>

```go
func SeniorEngineerEmails(emps []Employee) []string {
    seniors := Filter(emps, IsActive)
    seniors = Filter(seniors, InDept("Engineering"))
    seniors = Filter(seniors, StartedBefore(2020))
    seniors = Filter(seniors, EarnsAtLeast(100000))
    return Map(seniors, ToEmail)
}
```
</details>

## Stretch goal — Go 1.23 iterators

Convert your pipeline to use the `iter` package so no intermediate slices are allocated. See `iter.Seq`, `slices.Values`, and `slices.Collect`.

## Reflection

- Did the cyclomatic complexity of `SeniorEngineerEmails` go down?
- If a colleague needs "all senior salaries," can they reuse `IsActive`, `InDept`, etc.?
- Where is the *deepest* nested loop in your real codebase right now? Could you apply the same trick?
