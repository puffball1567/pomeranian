package kir

import (
	"strings"
	"testing"
)

func TestKenbiSourceReviewValidation(t *testing.T) {
	f := Function{Name: "Read", KenbiReview: "呼び出し順を確認。"}
	if err := validateKenbiReview(f); err != nil {
		t.Fatal(err)
	}
	m := Module{Functions: []Function{f}}
	if notes := m.KenbiReviewNotes(); len(notes) != 1 || notes[0] != f.KenbiReview || !m.NeedsSourceKenbi() {
		t.Fatalf("lost review check: %v", notes)
	}
	for _, note := range []string{"line one\nline two", "escape\x1b", "line separator\u2028next", "trailing \\", "trailing ??/"} {
		f.KenbiReview = note
		if err := validateKenbiReview(f); err == nil || !strings.Contains(err.Error(), "single-line review text") {
			t.Fatalf("accepted unsafe note %q: %v", note, err)
		}
	}
	f.KenbiReview = "Review the call"
	f.ForeignCPP = &ForeignCPP{}
	if err := validateKenbiReview(f); err == nil {
		t.Fatal("accepted a source review note on a foreign declaration")
	}
}
