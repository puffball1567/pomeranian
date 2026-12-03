package slicefull

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOracle(t *testing.T) {
	sliceFailure = uint32(0)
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
		{uint32(1), FullCapacity},
		{uint32(2), LimitedCapacityGrowth},
		{uint32(3), NilFullSlice},
		{uint32(4), DefinedSlice},
		{uint32(5), EvaluationOrder},
		{uint32(6), DefaultBounds},
	}
	for _, test := range tests {
		sliceFailure = test.marker
		if got := test.check(); got != uint32(0) {
			t.Fatalf("failure branch %d = %d, want 0", test.marker, got)
		}
	}
	for marker := uint32(1); marker <= uint32(6); marker++ {
		sliceFailure = marker
		if got := Result(); got != int64(marker) {
			t.Fatalf("Result failure %d = %d", marker, got)
		}
	}
	sliceFailure = uint32(0)
}

func TestFullSliceBoundsPanics(t *testing.T) {
	tests := []struct {
		name string
		call func() uint32
	}{
		{"low-above-high", func() uint32 { return InvalidLowHigh(int32(2), int32(1), int32(3)) }},
		{"high-above-max", func() uint32 { return InvalidHighMax(int32(0), int32(3), int32(2)) }},
		{"max-above-capacity", func() uint32 { return InvalidMaxCapacity(int32(0), int32(2), int32(4)) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("full slice did not panic")
				}
			}()
			test.call()
		})
	}
}
