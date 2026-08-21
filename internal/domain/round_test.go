package domain

import (
	"errors"
	"testing"
)

func TestOrbitalWindowAddsConjunctionJobsWithoutSharingSlice(t *testing.T) {
	b := OrbitalWindow{Code: "B-1", Method: "water-ph", Capacity: 3, ConjunctionJobs: []string{"s1"}}
	updated, err := b.AddConjunctionJobs([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.ConjunctionJobs[0] = "changed"
	if b.ConjunctionJobs[0] != "s1" {
		t.Fatal("orbital_window input slice was polluted")
	}
	if len(updated.ConjunctionJobs) != 2 {
		t.Fatalf("conjunction_jobs = %v", updated.ConjunctionJobs)
	}
}

func TestOrbitalWindowRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := OrbitalWindow{Code: "B-1", Method: "water-ph", Capacity: 2, ConjunctionJobs: []string{"s1"}}
	if _, err := b.AddConjunctionJobs([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddConjunctionJobs([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestOrbitalWindowValidation(t *testing.T) {
	if err := (OrbitalWindow{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (OrbitalWindow{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
