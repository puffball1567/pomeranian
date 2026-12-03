package imported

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

func TestDuplicatePrivateDependencyNamesStayIsolated(t *testing.T) {
	if got := Result(); got != int32(64) {
		t.Fatalf("Result() = %d, want 64", got)
	}
}
