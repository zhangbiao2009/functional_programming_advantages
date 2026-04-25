# Exercise 05 — Immutability for Concurrency

**Concept:** [§2.2 Immutability](../../functional_vs_imperative_programming.md#22-immutability)

## The problem

`VoteTally.Add` mutates a shared map. Run:

```bash
go run -race .
```

You'll see Go's race detector scream:

```
WARNING: DATA RACE
Read at 0x... by goroutine 7:
  main.(*VoteTally).Add ...
Previous write at 0x... by goroutine 5:
  main.(*VoteTally).Add ...
```

The "obvious" fix is to wrap every access in a `sync.Mutex`. That works but:

- All goroutines block each other on every increment.
- It's easy to forget the lock in some new method later.
- The shared mutable state is still there — just guarded.

## Your task — the FP way

Make `Counts` immutable. Each operation returns a NEW map without modifying the old one. Then:

1. Each goroutine builds its **own** tally (private, no sharing).
2. At the end, a pure `Merge` combines them.

```go
type Counts map[string]int

func AddVote(c Counts, candidate string) Counts {
    out := make(Counts, len(c)+1)
    for k, v := range c {
        out[k] = v
    }
    out[candidate]++
    return out
}

func Merge(a, b Counts) Counts {
    out := make(Counts, len(a)+len(b))
    for k, v := range a {
        out[k] += v
    }
    for k, v := range b {
        out[k] += v
    }
    return out
}
```

Each goroutine touches only its own private `Counts` value. **No locks. No races.**

## Acceptance criteria

```bash
go test -race ./...
```

- `main_test.go` keeps passing.
- After uncommenting `bonus_test.go`, `TestConcurrentTallyIsRaceFree` passes under `-race`.
- No `sync.Mutex` in your solution.

## Reflection

- The original code is "fast" — until it crashes. The immutable version copies the map on every write. Is that bad?
  - For 1000 votes per goroutine, no.
  - For a hot loop processing millions of items per second on one goroutine, **yes** — keep mutation but contain it inside the goroutine. The point isn't "always immutable"; it's "no sharing of mutable state across goroutines."
- Real-world variant: instead of copying maps, pass a `chan string` of votes to a single tally goroutine. Same FP principle: ownership is exclusive, not shared.
