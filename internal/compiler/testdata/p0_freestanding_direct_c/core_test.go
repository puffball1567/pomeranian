package freestandingdirectc

import "testing"

func TestResult(t *testing.T) {
	if got := Result(); got != 682 {
		t.Fatalf("Result() = %d, want 682", got)
	}
}
