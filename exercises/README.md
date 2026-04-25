# FP Refactoring Exercises

Hands-on exercises that map directly to the concepts in `../functional_vs_imperative_programming.md`. Each exercise starts with **runnable, working code** that has a specific problem. Your job is to refactor it using FP techniques.

## How to use

```bash
cd exercises/01-pure-functions
go test ./...      # see what currently passes / what hurts
go run .           # see the program work
```

Then read `README.md` in that directory and refactor `main.go` until the **bonus tests** pass too.

## The Exercises

| # | Topic | Concept From Guide |
|---|---|---|
| [01-pure-functions](./01-pure-functions/) | Extract pure decision logic from a function that mixes I/O and business rules | §2.1, §6.4 |
| [02-state-as-types](./02-state-as-types/) | Replace a `Status int` + ghost fields with distinct types per state | §2.3, §6.1 |
| [03-actions-as-data](./03-actions-as-data/) | Refactor a function that directly calls DB/email into one that returns `[]Action` | §2.4 |
| [04-pipeline](./04-pipeline/) | Replace a deeply-nested `for + if + append` loop with filter/map style | §7 |
| [05-immutability](./05-immutability/) | Fix a concurrent data race by making state immutable | §2.2 |
| [06-state-transitions](./06-state-transitions/) | Add a guarded transition function with proper validation | §6.3 |

## How to verify

Each exercise ships with two test files:

- `main_test.go` — tests that already pass (showing current behavior)
- `bonus_test.go` — tests that document the **target behavior** after refactoring

A successful refactoring keeps `main_test.go` green **and** turns `bonus_test.go` green.

## Difficulty progression

Exercises are roughly ordered from easiest (pure function extraction) to most involved (full state-machine refactor). If you only have time for two, do **#01** and **#02** — they cover the highest-leverage techniques.
