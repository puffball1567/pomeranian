package freestandingdirectcbool

import "testing"

func TestResult(t *testing.T) {
	if !Result() {
		t.Fatal("Result() = false, want true")
	}
}
