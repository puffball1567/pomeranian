package arrayconversion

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
	want, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if got := Result(); got != want {
		t.Fatalf("Result() = %d, want %d", got, want)
	}
}

func TestShortCopyPanics(t *testing.T) {
	panicked := false
	func() {
		defer func() {
			panicked = recover() != nil
		}()
		ShortCopy(make([]byte, 2))
	}()
	if !panicked {
		t.Fatal("short Go slice-to-array conversion did not panic")
	}
}

func TestShortViewPanics(t *testing.T) {
	panicked := false
	func() {
		defer func() {
			panicked = recover() != nil
		}()
		ShortView(make([]byte, 2))
	}()
	if !panicked {
		t.Fatal("short Go slice-to-array pointer conversion did not panic")
	}
}
