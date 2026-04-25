package main

import "testing"

func TestEdit_OnDraftOK(t *testing.T) {
	d := &Document{ID: "d1", Status: StatusDraft, Body: "old"}
	if err := Edit(d, "new"); err != nil {
		t.Fatal(err)
	}
	if d.Body != "new" {
		t.Errorf("body = %q, want %q", d.Body, "new")
	}
}

func TestPublish_OnDraftOK(t *testing.T) {
	d := &Document{ID: "d1", Status: StatusDraft}
	if err := Publish(d, "https://x"); err != nil {
		t.Fatal(err)
	}
	if d.Status != StatusPublished {
		t.Errorf("status = %d, want %d", d.Status, StatusPublished)
	}
}

func TestEdit_OnPublishedFails(t *testing.T) {
	d := &Document{Status: StatusPublished}
	if err := Edit(d, "x"); err == nil {
		t.Fatal("expected error when editing published doc")
	}
}
