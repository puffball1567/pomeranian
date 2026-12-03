package freestandingdirectcif

import "testing"

func TestResult(t *testing.T) {
	if got := Result(); got != 177 {
		t.Fatalf("Result() = %d, want 177", got)
	}
}
