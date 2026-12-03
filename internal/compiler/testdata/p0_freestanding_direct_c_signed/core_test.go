package freestandingdirectcsigned

import "testing"

func TestResult(t *testing.T) {
	if got := Result(); got != 97553 {
		t.Fatalf("Result() = %d, want 97553", got)
	}
}
