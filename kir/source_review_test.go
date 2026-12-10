package kir

import (
	"strings"
	"testing"
)

func TestKoichiroSourceReviewValidation(t *testing.T) {
	f := Function{Name: "Read", KoichiroReview: "呼び出し順を確認。"}
	if err := validateKoichiroReview(f); err != nil {
		t.Fatal(err)
	}
	m := Module{Functions: []Function{f}}
	if notes := m.KoichiroReviewNotes(); len(notes) != 1 || notes[0] != f.KoichiroReview || !m.NeedsSourceKoichiro() {
		t.Fatalf("lost review check: %v", notes)
	}
	for _, note := range []string{"line one\nline two", "escape\x1b", "line separator\u2028next", "trailing \\", "trailing ??/"} {
		f.KoichiroReview = note
		if err := validateKoichiroReview(f); err == nil || !strings.Contains(err.Error(), "single-line review text") {
			t.Fatalf("accepted unsafe note %q: %v", note, err)
		}
	}
	f.KoichiroReview = "Review the call"
	f.ForeignCPP = &ForeignCPP{}
	if err := validateKoichiroReview(f); err == nil {
		t.Fatal("accepted a source review note on a foreign declaration")
	}
}
