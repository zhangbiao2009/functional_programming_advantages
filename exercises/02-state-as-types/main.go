package main

import (
	"errors"
	"fmt"
	"time"
)

// --- The problem ---
//
// A Document goes through three lifecycle stages: Draft, Published, Archived.
// Right now, that's encoded as `Status int`, with a giant struct that has
// every possibly-needed field. Half the fields are nil/zero in any given
// state. Every function that touches a Document has to start with
// "if doc.Status != X { return error }" and there's nothing stopping you
// from reading PublishedAt on a Draft.
//
// EXERCISE:
//   Replace this design with three distinct types — Draft, Published,
//   Archived — that each hold ONLY the fields valid in that state.
//   Make Publish, Archive, and Edit operations live on the right type
//   so misuse becomes a compile error.

const (
	StatusDraft     = 1
	StatusPublished = 2
	StatusArchived  = 3
)

type Document struct {
	ID    string
	Title string
	Body  string

	Status int

	// Only meaningful when Published
	PublishedAt time.Time
	PublishURL  string

	// Only meaningful when Archived
	ArchivedAt    time.Time
	ArchiveReason string
}

// Edit only makes sense for drafts. The check is easy to forget.
func Edit(d *Document, newBody string) error {
	if d.Status != StatusDraft {
		return errors.New("can only edit drafts")
	}
	d.Body = newBody
	return nil
}

// Publish moves a draft to published. Easy to forget the status check.
func Publish(d *Document, url string) error {
	if d.Status != StatusDraft {
		return errors.New("can only publish drafts")
	}
	d.Status = StatusPublished
	d.PublishedAt = time.Now()
	d.PublishURL = url
	return nil
}

// Archive moves a published doc to archived.
func Archive(d *Document, reason string) error {
	if d.Status != StatusPublished {
		return errors.New("can only archive published docs")
	}
	d.Status = StatusArchived
	d.ArchivedAt = time.Now()
	d.ArchiveReason = reason
	return nil
}

// Render is broken: it reads PublishedAt and PublishURL even for archived
// docs, where those fields can be stale or empty. Nothing prevents this.
func Render(d *Document) string {
	return fmt.Sprintf("%s @ %s (status=%d)", d.Title, d.PublishURL, d.Status)
}

func main() {
	d := &Document{ID: "d1", Title: "Hello", Body: "World", Status: StatusDraft}

	_ = Edit(d, "Updated body")
	_ = Publish(d, "https://example.com/hello")

	// Oops — calling Edit after publish silently fails (returns error)
	// instead of being prevented at compile time.
	if err := Edit(d, "sneaky update"); err != nil {
		fmt.Println("can't edit:", err)
	}

	fmt.Println(Render(d))
}
