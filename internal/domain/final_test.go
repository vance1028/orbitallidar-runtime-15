package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []ConjunctionJob{{ID: "a", TaskCode: "A", Status: ConjunctionJobAccepted}, {ID: "c", TaskCode: "C", Status: ConjunctionJobAccepted}, {ID: "b", TaskCode: "B", Status: ConjunctionJobAccepted}}
	got := SearchConjunctionJobs(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSamePassWindowRequiresAllConjunctionJobsToMatch(t *testing.T) {
	if !SamePassWindow([]ConjunctionJob{{PassWindowID: "p"}, {PassWindowID: "p"}}) {
		t.Fatal("same cases rejected")
	}
	if SamePassWindow([]ConjunctionJob{{PassWindowID: "p"}, {PassWindowID: "q"}}) {
		t.Fatal("different cases accepted")
	}
}

func TestConjunctionIncidentRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := ConjunctionIncident{ConjunctionJobID: "s", Kind: "reassess", Status: ConjunctionIncidentOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestOrbitalWindowRejectsBlankConjunctionJobID(t *testing.T) {
	b := OrbitalWindow{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddConjunctionJobs([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestPassWindowSummaryContainsStableFields(t *testing.T) {
	p := PassWindow{ID: "p", Code: "P-1", Status: PassWindowDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
