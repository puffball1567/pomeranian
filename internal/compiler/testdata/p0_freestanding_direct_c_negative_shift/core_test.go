package freestandingdirectcnegativeshift

import "testing"

func TestResultPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Result() did not panic on a negative shift count")
		}
	}()
	_ = Result()
}
