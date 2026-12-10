package main

import (
	"strings"
	"testing"
)

func TestRunCountsTestsAndFailures(t *testing.T) {
	r := newRun(plan{packages: []string{"tests/feature/ledger", "tests/feature/owners"}, total: 2})
	for _, e := range []event{
		{Action: "start", Package: "app/tests/feature/ledger"},
		{Action: "pass", Package: "app/tests/feature/ledger", Test: "TestGood"},
		{Action: "output", Package: "app/tests/feature/ledger", Test: "TestBad/sub", Output: "want 1, got 2\n"},
		{Action: "fail", Package: "app/tests/feature/ledger", Test: "TestBad/sub"},
		{Action: "fail", Package: "app/tests/feature/ledger", Test: "TestBad"},
		{Action: "fail", Package: "app/tests/feature/ledger", Elapsed: 2},
		{Action: "pass", Package: "app/tests/feature/owners", Test: "TestFine"},
		{Action: "pass", Package: "app/tests/feature/owners", Elapsed: 1},
	} {
		r.record(e)
	}

	done, bad, tests := r.count()
	if done != 2 || bad != 1 || tests != 3 || r.failedTests() != 1 {
		t.Errorf("done %d, bad %d, tests %d, failed %d; want 2, 1, 3, 1", done, bad, tests, r.failedTests())
	}
	if out := r.rooms[0].failures[0].out; !strings.Contains(out, "want 1, got 2") {
		t.Errorf("the failure lost its output: %q", out)
	}
	if again := r.retry(); len(again.packages) != 1 || again.packages[0] != "tests/feature/ledger" {
		t.Errorf("retry runs %v, want only the failed package", again.packages)
	}
}

func TestTheHotelKeepsItsShape(t *testing.T) {
	plain = false
	defer func() { plain = true }()
	packages := strings.Split(strings.Repeat("a ", 37)+"a", " ")
	s := newScreen(newRun(plan{packages: packages, steps: fullSteps()}))
	for i, room := range s.run.rooms {
		room.state = state(i % 4)
	}
	hotel := s.hotel()
	for _, floor := range hotel[2:] {
		if width(floor) != width(hotel[2]) {
			t.Errorf("floor %q is %d wide, want %d", floor, width(floor), width(hotel[2]))
		}
	}
	for _, line := range s.frame() {
		if width(line) > 78 {
			t.Errorf("line is %d wide, want at most 78: %q", width(line), line)
		}
	}
}
