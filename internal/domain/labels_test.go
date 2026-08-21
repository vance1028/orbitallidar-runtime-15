package domain

import "testing"

func TestNormalizeLabelsCopiesAndCleansValues(t *testing.T) {
	labels := map[string]string{" Orbital_Station ": " North ", "": "ignored", "empty": " "}
	got := NormalizeLabels(labels)
	if got["orbital_station"] != "North" || len(got) != 1 {
		t.Fatalf("labels=%v", got)
	}
	got["orbital_station"] = "changed"
	if labels[" Orbital_Station "] != " North " {
		t.Fatal("source labels were mutated")
	}
}
