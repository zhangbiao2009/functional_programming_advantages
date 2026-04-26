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

type Draft struct {
	ID, Title,
	Body string
}
type Published struct {
	ID, Title, Body, URL string
	At                   time.Time
}
type Archived struct {
	ID, Title, Body, Reason string
	At                      time.Time
}

func (d Draft) Edit(newBody string) Draft {
	return Draft{ID: d.ID, Title: d.Title, Body: newBody}
}

func (d Draft) Publish(url string) Published {
	return Published{ID: d.ID, Title: d.Title, Body: d.Body, URL: url, At: time.Now()}
}

func (p Published) Render() string {
	return fmt.Sprintf("%s @ %s (published at %s)", p.Title, p.URL, p.At)
}

func (p Published) Archive(reason string) Archived {
	return Archived{ID: p.ID, Title: p.Title, Body: p.Body, Reason: reason, At: time.Now()}
}

func main() {
	d := Draft{ID: "d1", Title: "Hello", Body: "World"}

	d2 := d.Edit("Updated body")
	p := d2.Publish("https://example.com/hello")
	// p.Edit("sneaky update") // <-- compile error: Published has no Edit method

	fmt.Println(p.Render())
	a := p.Archive("outdated")
	_ = a // avoid "declared and not used" error

	// a.Edit("x")        // <-- compile error: Archived has no Edit method
	// a.Publish("...")  // <-- compile error: Archived has no Publish method
	//fmt.Println(a.Render())  // <-- compile error: Archived has no Render method

}

// --- The problem is that the functions below have to check the status ---
// This is easy to forget and leads to runtime errors instead of compile errors.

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

/*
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
*/
