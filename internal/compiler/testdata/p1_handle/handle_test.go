package handlefixture

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOracle(t *testing.T) {
	raw, err := os.ReadFile("oracle.txt")
	if err != nil {
		t.Fatal(err)
	}
	want, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 32)
	if err != nil {
		t.Fatal(err)
	}
	if got := Result(); int64(got) != want {
		t.Fatalf("Result() = %d, want %d", got, want)
	}
}

func TestReferenceSwitchIdentity(t *testing.T) {
	first := NewCounter(int32(1))
	second := NewCounter(int32(1))
	if !SameReference(first, first) || SameReference(first, second) {
		t.Fatal("pointer switch did not use reference identity")
	}
	if !NilPointer(nil) || NilPointer(first) {
		t.Fatal("pointer switch did not preserve nil matching")
	}
}
