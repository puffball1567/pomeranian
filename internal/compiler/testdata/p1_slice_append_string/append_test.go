package sliceappendstring

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOracle(t *testing.T) {
	stringAppendFailure = uint32(0)
	raw, err := os.ReadFile("oracle.txt")
	if err != nil {
		t.Fatal(err)
	}
	want, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if got := Result(); got != want {
		t.Fatalf("Result() = %d, want %d", got, want)
	}
}

func TestFailureBranches(t *testing.T) {
	tests := []struct {
		marker uint32
		check  func() uint32
	}{
		{uint32(1), WithinCapacity},
		{uint32(2), Growth},
		{uint32(6), Growth},
		{uint32(3), NilAndEmpty},
		{uint32(4), DefinedTypes},
		{uint32(5), EvaluationOrder},
	}
	for _, test := range tests {
		stringAppendFailure = test.marker
		if got := test.check(); got != uint32(0) {
			t.Fatalf("failure branch %d = %d, want 0", test.marker, got)
		}
	}
	for marker := uint32(1); marker <= uint32(5); marker++ {
		stringAppendFailure = marker
		if got := Result(); got != int64(marker) {
			t.Fatalf("Result failure %d = %d", marker, got)
		}
	}
	stringAppendFailure = uint32(0)
}
