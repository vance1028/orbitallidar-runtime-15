package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]ConjunctionJob{{Status: ConjunctionJobAccepted}, {Status: ConjunctionJobAccepted}, {Status: ConjunctionJobRejected}})
	if counts[ConjunctionJobAccepted] != 2 || counts[ConjunctionJobRejected] != 1 || counts[ConjunctionJobVerified] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestPassWindowProgressCompleteRequiresNoRejectedConjunctionJobs(t *testing.T) {
	progress := PassWindowProgress{Required: 2, Completed: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestStationOperatorCanAction(t *testing.T) {
	station_operator := StationOperator{ID: "o", Name: "Supervisor", Role: RoleSafetySupervisor}
	if !station_operator.Can("archive") || !station_operator.Can("review_ranging_report") {
		t.Fatal("safety_supervisor permissions missing")
	}
	field := StationOperator{ID: "f", Name: "Field", Role: RoleOrbitalStationOperator}
	if field.Can("archive") {
		t.Fatal("orbital_station_operator can archive")
	}
}
