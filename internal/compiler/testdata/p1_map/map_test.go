package mapfixture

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
	want, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 32)
	if err != nil {
		t.Fatal(err)
	}
	if got := Result(); uint64(got) != want {
		t.Fatalf("Result() = %d, want %d", got, want)
	}
}

func TestGoMapFailureContracts(t *testing.T) {
	for _, test := range []struct {
		name string
		run  func()
	}{
		{"nil write", NilWrite},
	} {
		t.Run(test.name, func(t *testing.T) {
			deferred := false
			func() {
				defer func() {
					deferred = recover() != nil
				}()
				test.run()
			}()
			if !deferred {
				t.Fatal("Go operation did not panic")
			}
		})
	}
}
