package kir

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

func hasCPPUnique(functions []Function) bool {
	return slices.ContainsFunc(functions, func(f Function) bool { return f.CPPUnique != "" })
}

// These controls are only analyzed. They are never part of emitted C++.
const cppUniqueControl = `
const int* kir_retained_pointer;
// @unique(kirExclusive)
int kir_equal_pointer_pair(const int* kirExclusive, const int* other) {
    return *kirExclusive + *other;
}
int kir_alias_control(int value) { return kir_equal_pointer_pair(&value, &value); }
// @unique(kirEscaping)
void kir_escape_control(const int* kirEscaping) { kir_retained_pointer = kirEscaping; }
// @koichiro
`

func validateCPPUniqueControl(data []byte, _ string) error {
	var report struct {
		Version  int
		Tool     string
		Findings []struct{ Code, Message string }
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid Koichiro @unique control report: %w", err)
	}
	if report.Version != 1 || report.Tool != "koichiro" {
		return fmt.Errorf("invalid Koichiro @unique control report")
	}
	for _, want := range []struct{ code, subject string }{
		{"UNIQUE_ALIASED", "kir_equal_pointer_pair"},
		{"UNIQUE_ESCAPES", "kirEscaping"},
	} {
		if !slices.ContainsFunc(report.Findings, func(f struct{ Code, Message string }) bool {
			return f.Code == want.code && strings.Contains(f.Message, "'"+want.subject+"'")
		}) {
			return fmt.Errorf("Koichiro @unique control did not detect %s (%s)", want.code, want.subject)
		}
	}
	return nil
}
