package koichirochecks

import (
	"strings"
	"testing"
)

func TestUnvouchReallocRetainsCodeAndPositions(t *testing.T) {
	literal := `"/* @realloc */"`
	annotation := "r = realloc(p, 2); " + ReallocMarker
	source := literal + "\n" + annotation + "\n// " + ReallocMarker
	filtered, count := UnvouchRealloc(source)
	expected := literal + "\n" + strings.TrimSuffix(annotation, ReallocMarker) +
		strings.Repeat(" ", len(ReallocMarker)) + "\n// " + ReallocMarker
	if count != 1 || len(filtered) != len(source) || filtered != expected {
		t.Fatalf("incorrect check source or marker count: %d, %q", count, filtered)
	}
}
