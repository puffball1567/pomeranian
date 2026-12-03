package integerenum

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOracle(t *testing.T) {
	enumFailure = uint32(0)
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
		{uint32(1), ValuesAndConversions},
		{uint32(2), SwitchMapOrderAndMethod},
		{uint32(3), ImportedTypeConstantsAndMethods},
	}
	for _, test := range tests {
		enumFailure = test.marker
		if got := test.check(); got != uint32(0) {
			t.Fatalf("failure branch %d = %d, want 0", test.marker, got)
		}
	}
	for marker := uint32(1); marker <= uint32(3); marker++ {
		enumFailure = marker
		if got := Result(); got != int64(marker) {
			t.Fatalf("Result failure %d = %d", marker, got)
		}
	}
	enumFailure = uint32(0)
}
