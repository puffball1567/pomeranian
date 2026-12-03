package stringslice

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
		{uint32(1), RawBytes},
		{uint32(2), DefinedString},
		{uint32(3), EmptyRange},
		{uint32(4), EvaluationOrder},
		{uint32(5), DefaultBounds},
	}
	for _, test := range tests {
		sliceFailure = test.marker
		if got := test.check(); got != uint32(0) {
			t.Fatalf("failure branch %d = %d, want 0", test.marker, got)
		}
	}
	for marker := uint32(1); marker <= uint32(5); marker++ {
		sliceFailure = marker
		if got := Result(); got != int64(marker) {
			t.Fatalf("Result failure %d = %d", marker, got)
		}
	}
	sliceFailure = uint32(0)
}

func TestStringSliceBoundsPanics(t *testing.T) {
	tests := []struct {
		name string
		call func() string
	}{
		{"low-above-high", func() string { return InvalidLowHigh("abc", int32(2), int32(1)) }},
		{"negative-low", func() string { return InvalidNegative("abc", int32(-1), int32(1)) }},
		{"high-above-length", func() string { return InvalidHighLength("abc", int32(0), int32(4)) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("string slice did not panic")
				}
			}()
			test.call()
		})
	}
}
