package main

import (
	"fmt"
	"sync"
)

// --- The problem ---
//
// VoteTally counts votes from many goroutines. Run with:
//
//   go run -race .
//
// You will see:
//
//   WARNING: DATA RACE
//
// The counter mutates a shared map without protection. Even worse, the
// solution most people reach for first — wrapping every access in a
// mutex — works, but is easy to get wrong and serializes all reads.
//
// EXERCISE:
//   Refactor to an immutable design. The "counter" never mutates an
//   existing map; instead, each operation returns a NEW map. Combine
//   per-goroutine results at the end. The bonus tests document the
//   target shape.

type VoteTally struct {
	counts map[string]int
}

func NewVoteTally() *VoteTally {
	return &VoteTally{counts: make(map[string]int)}
}

// THIS IS THE BUG: concurrent map writes + reads = data race.
func (t *VoteTally) Add(candidate string) {
	t.counts[candidate]++
}

func (t *VoteTally) Total(candidate string) int {
	return t.counts[candidate]
}

func main() {
	tally := NewVoteTally()

	var wg sync.WaitGroup
	candidates := []string{"alice", "bob", "carol"}

	for _, c := range candidates {
		for i := 0; i < 1000; i++ {
			wg.Add(1)
			go func(name string) {
				defer wg.Done()
				tally.Add(name) // RACE
			}(c)
		}
	}
	wg.Wait()

	for _, c := range candidates {
		fmt.Printf("%s: %d\n", c, tally.Total(c))
	}
}
