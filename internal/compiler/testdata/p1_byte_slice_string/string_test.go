package byteslicestring

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOracle(t *testing.T) {
	conversionFailure = uint32(0)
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
	checks := []func() uint32{RawBytesAndCopy, VisibleRange, NilAndEmpty, DefinedTypes, EvaluationOnce}
	for index, check := range checks {
		conversionFailure = uint32(index + 1)
		if got := check(); got != uint32(0) {
			t.Fatalf("failure branch %d = %d, want 0", index+1, got)
		}
	}
	for marker := uint32(1); marker <= uint32(5); marker++ {
		conversionFailure = marker
		if got := Result(); got != int64(marker) {
			t.Fatalf("Result failure %d = %d", marker, got)
		}
	}
	conversionFailure = uint32(0)
}
