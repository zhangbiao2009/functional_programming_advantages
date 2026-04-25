package main

import (
	"sync"
	"testing"
)

// Bonus test: the *correctness under concurrency* test.
//
// Run with:    go test -race ./...
//
// Target design: a pure function that takes a vote and a snapshot
// (immutable) of the current counts and returns a NEW snapshot. Then
// goroutines build per-shard tallies independently, and a final Merge
// combines them.
//
//   type Counts map[string]int                         // treat as immutable
//   func AddVote(c Counts, candidate string) Counts    // returns NEW map
//   func Merge(a, b Counts) Counts                     // pure
//
// No locks required.

// Uncomment after refactoring.

/*
func TestConcurrentTallyIsRaceFree(t *testing.T) {
	const goroutines = 10
	const votesPer = 1000

	results := make(chan Counts, goroutines)
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			local := Counts{} // each goroutine has its OWN tally
			for i := 0; i < votesPer; i++ {
				local = AddVote(local, "alice")
			}
			results <- local
		}()
	}
	wg.Wait()
	close(results)

	final := Counts{}
	for r := range results {
		final = Merge(final, r)
	}

	want := goroutines * votesPer
	if final["alice"] != want {
		t.Errorf("alice = %d, want %d", final["alice"], want)
	}
}
*/

func TestBonusReady(t *testing.T) {
	_ = sync.WaitGroup{} // keep import alive in commented-out file
	t.Skip("Refactor to AddVote(Counts, string) Counts + Merge, then uncomment bonus.")
}
