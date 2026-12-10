package koichirogate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewFindingsRequireExactSourceNotes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "program.cpp")
	const note = "Check the copy."
	code := "// @llm " + note + "\nvoid first() {}\n// @llm " + note + "\nvoid second() {}\n"
	if err := os.WriteFile(path, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := locateReviewNotes([]string{path}, []string{note}); err == nil {
		t.Fatal("accepted an undeclared duplicate")
	}
	first := Finding{File: path, Line: 1, Code: "LLM_REVIEW", Severity: "advisory", Message: "advisory (author note for AI review): " + note}
	second := first
	second.Line = 3
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	relative := first
	relative.File, err = filepath.Rel(cwd, path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		reports []Finding
		want    string
	}{
		{"match", []Finding{second, first}, ""},
		{"relative path", []Finding{second, relative}, ""},
		{"missing", []Finding{first}, "omitted"},
		{"duplicate", []Finding{first, first}, "unexpected"},
		{"unrelated advisory", []Finding{first, second, {File: path, Line: 2, Code: "UNKNOWN_VAR", Severity: "advisory"}}, "unexpected"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected, err := locateReviewNotes([]string{path}, []string{note, note})
			if err != nil {
				t.Fatal(err)
			}
			err = validateReviewFindings(expected, tc.reports)
			if (tc.want == "" && err != nil) || (tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want))) {
				t.Fatalf("wanted %q, got %v", tc.want, err)
			}
		})
	}
}
