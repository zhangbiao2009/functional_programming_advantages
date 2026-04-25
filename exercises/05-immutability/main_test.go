package main

import "testing"

// This single-goroutine test passes trivially.
// The whole point of this exercise is what happens with `go test -race`.
func TestSingleThreadedTallyWorks(t *testing.T) {
	tally := NewVoteTally()
	tally.Add("alice")
	tally.Add("alice")
	tally.Add("bob")

	if got := tally.Total("alice"); got != 2 {
		t.Errorf("alice = %d, want 2", got)
	}
	if got := tally.Total("bob"); got != 1 {
		t.Errorf("bob = %d, want 1", got)
	}
}
