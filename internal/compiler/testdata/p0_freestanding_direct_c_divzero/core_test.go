package freestandingdirectcdivzero

import "testing"

func TestResultPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Result() did not panic on integer division by zero")
		}
	}()
	_ = Result()
}
