package main

import "testing"

// Bonus tests: target design has these reusable pieces:
//
//   func IsActive(e Employee) bool
//   func InDept(name string) func(Employee) bool   // closure-based predicate
//   func StartedBefore(year int) func(Employee) bool
//   func EarnsAtLeast(amount float64) func(Employee) bool
//
//   func Filter[T any](xs []T, pred func(T) bool) []T
//   func Map[T, U any](xs []T, f func(T) U) []U
//
//   func ToEmail(e Employee) string
//
// Then SeniorEngineerEmails becomes:
//
//   seniors := Filter(emps, IsActive)
//   seniors = Filter(seniors, InDept("Engineering"))
//   seniors = Filter(seniors, StartedBefore(2020))
//   seniors = Filter(seniors, EarnsAtLeast(100000))
//   return Map(seniors, ToEmail)

// Uncomment after refactoring.

/*
func TestPredicatesAreReusable(t *testing.T) {
	emps := sampleEmployees()

	// Reuse "active engineers" elsewhere
	activeEngineers := Filter(Filter(emps, IsActive), InDept("Engineering"))
	if len(activeEngineers) != 4 {
		t.Errorf("expected 4 active engineers, got %d", len(activeEngineers))
	}

	// Reuse "earns at least 100k" elsewhere
	highEarners := Filter(emps, EarnsAtLeast(100000))
	if len(highEarners) != 5 {
		t.Errorf("expected 5 high earners, got %d", len(highEarners))
	}
}

func TestComposesViaMap(t *testing.T) {
	emps := sampleEmployees()
	names := Map(Filter(emps, IsActive), func(e Employee) string { return e.Name })
	if len(names) != 5 {
		t.Errorf("expected 5 active names, got %d", len(names))
	}
}
*/

func TestBonusReady(t *testing.T) {
	t.Skip("Add Filter/Map + named predicates, then uncomment bonus tests.")
}
