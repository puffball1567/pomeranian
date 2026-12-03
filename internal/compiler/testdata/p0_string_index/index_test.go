package stringindex

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOracle(t *testing.T) {
	indexFailure = uint32(0)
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
		{uint32(3), EvaluationOrder},
	}
	for _, test := range tests {
		indexFailure = test.marker
		if got := test.check(); got != uint32(0) {
			t.Fatalf("failure branch %d = %d, want 0", test.marker, got)
		}
	}
	for marker := uint32(1); marker <= uint32(3); marker++ {
		indexFailure = marker
		if got := Result(); got != int64(marker) {
			t.Fatalf("Result failure %d = %d", marker, got)
		}
	}
	indexFailure = uint32(0)
}

func TestStringIndexBoundsPanics(t *testing.T) {
	tests := []struct {
		name string
		call func() byte
	}{
		{"negative", func() byte { return InvalidNegative("abc", int32(-1)) }},
		{"equal-length", func() byte { return InvalidLength("abc", int32(3)) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("string index did not panic")
				}
			}()
			test.call()
		})
	}
}
