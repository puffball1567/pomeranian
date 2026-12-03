package freestandingdirectclocals

import "testing"

func TestResult(t *testing.T) {
	if got := Result(); got != 15 {
		t.Fatalf("Result() = %d, want 15", got)
	}
}
