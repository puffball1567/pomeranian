package tree

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOwnershipWorkload(t *testing.T) {
	raw, err := os.ReadFile("oracle.txt")
	if err != nil {
		t.Fatal(err)
	}
	want, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 32)
	if err != nil {
		t.Fatal(err)
	}
	document := NewDocument()
	section := new(Section)
	Attach(document, section)
	if OwnerOf(section) != document {
		t.Fatal("weak-mapped Go edge lost its owner before release")
	}
	if got := document.Count(); int64(got) != want {
		t.Fatalf("Count() = %d, want %d", got, want)
	}
	if got := Result(); int64(got) != want {
		t.Fatalf("Result() = %d, want %d", got, want)
	}
}
