package main

import "testing"

// Bonus tests: after refactoring, these should illustrate that misuse
// is no longer "an error returned at runtime" but "a compile error."
//
// Target design:
//
//   type Draft     struct { ID, Title, Body string }
//   type Published struct { ID, Title, Body, URL string; At time.Time }
//   type Archived  struct { ID, Title, Body, Reason string; At time.Time }
//
//   func (d Draft)     Edit(newBody string) Draft
//   func (d Draft)     Publish(url string)  Published
//   func (p Published) Archive(reason string) Archived
//
// Note: NO Edit on Published or Archived. NO Publish on Archived. The
// compiler enforces the lifecycle.

// Uncomment after refactoring.

/*
func TestNewDesign_LifecycleHappyPath(t *testing.T) {
	d := Draft{ID: "d1", Title: "T", Body: "B"}
	d2 := d.Edit("B2")
	if d2.Body != "B2" {
		t.Errorf("body = %q, want B2", d2.Body)
	}

	p := d2.Publish("https://x")
	if p.URL != "https://x" {
		t.Errorf("url = %q", p.URL)
	}

	a := p.Archive("outdated")
	if a.Reason != "outdated" {
		t.Errorf("reason = %q", a.Reason)
	}
}

// THIS TEST DOES NOT NEED TO COMPILE — it documents the safety property.
// After refactoring, try writing the line below in main.go:
//
//   var p Published
//   p.Edit("x")        // <-- should be a compile error
//   var a Archived
//   a.Publish("...")   // <-- should be a compile error
//
// You should not be able to express illegal transitions.
*/

func TestBonusReady(t *testing.T) {
	t.Skip("Refactor to Draft/Published/Archived types and uncomment bonus tests.")
}
