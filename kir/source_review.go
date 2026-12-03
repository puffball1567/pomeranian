package kir

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func validateKenbiReview(f Function) error {
	note := f.KenbiReview
	if note == "" {
		return nil
	}
	if f.ForeignCPP != nil {
		return fmt.Errorf("@llm requires a named source function")
	}
	// Keep the generated annotation on one physical line regardless of the
	// selected C++ toolchain's line-splicing mode.
	if !utf8.ValidString(note) || strings.TrimSpace(note) != note ||
		strings.IndexFunc(note, unicode.IsControl) >= 0 || strings.ContainsAny(note, "\u2028\u2029") ||
		strings.HasSuffix(note, "\\") || strings.HasSuffix(note, "??/") {
		return fmt.Errorf("function %s @llm requires single-line review text without a line continuation", f.Name)
	}
	return nil
}

// KenbiReviewNotes returns the source notes expected in the generated C++ unit.
func (m Module) KenbiReviewNotes() []string {
	var notes []string
	for _, f := range m.Functions {
		if f.KenbiReview != "" {
			notes = append(notes, f.KenbiReview)
		}
	}
	return notes
}
