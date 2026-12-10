package koichirogate

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

type reviewLocation struct {
	file string
	line int
}

// The source pipeline supplies trusted KIR notes and checks one generated
// translation unit. Ordinary C++ checks do not admit review findings.
func locateReviewNotes(files, notes []string) (map[reviewLocation]string, error) {
	if len(notes) == 0 {
		return nil, nil
	}
	if len(files) != 1 {
		return nil, fmt.Errorf("source review notes require one generated C++ implementation")
	}
	path, err := filepath.Abs(files[0])
	if err != nil {
		return nil, err
	}
	code, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	remaining := make(map[string]int, len(notes))
	for _, note := range notes {
		remaining[note]++
	}
	expected := make(map[reviewLocation]string, len(notes))
	for index, text := range bytes.Split(code, []byte{'\n'}) {
		line := index + 1
		note, ok := bytes.CutPrefix(text, []byte("// @llm "))
		if !ok {
			continue
		}
		message := string(note)
		if remaining[message] == 0 {
			return nil, fmt.Errorf("unexpected @llm note at generated C++ line %d", line)
		}
		remaining[message]--
		expected[reviewLocation{path, line}] = message
	}
	if len(expected) != len(notes) {
		return nil, fmt.Errorf("generated C++ contains %d of %d source review notes", len(expected), len(notes))
	}
	return expected, nil
}

func validateReviewFindings(expected map[reviewLocation]string, findings []Finding) error {
	const prefix = "advisory (author note for AI review): "
	if len(expected) == 0 && len(findings) != 0 {
		return fmt.Errorf("unexpected Koichiro findings")
	}
	for _, finding := range findings {
		path, err := filepath.Abs(finding.File)
		if err != nil {
			return fmt.Errorf("invalid Koichiro finding path: %w", err)
		}
		location := reviewLocation{path, finding.Line}
		note, ok := expected[location]
		if !ok || finding.Code != "LLM_REVIEW" || finding.Severity != "advisory" ||
			finding.Message != prefix+note {
			return fmt.Errorf("unexpected Koichiro finding %s at line %d", finding.Code, finding.Line)
		}
		delete(expected, location)
	}
	if len(expected) != 0 {
		return fmt.Errorf("Koichiro omitted %d LLM_REVIEW diagnostics", len(expected))
	}
	return nil
}
