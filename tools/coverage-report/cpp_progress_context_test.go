package main

import "testing"

func TestSourcePlanSummaryUsesItsOwnRows(t *testing.T) {
	rows := []backendCapability{{Status: syntaxSupported}, {Status: syntaxPartial}, {Status: syntaxUnsupported}}
	s := sourcePlanSummary(rows)
	if s.Total != 3 || s.Usable != 2 || s.Supported != 1 || s.Partial != 1 || s.Pending != 1 {
		t.Fatal("context must count its own plan, not correspondence defaults", s)
	}
	rows[2].Status = syntaxPartial
	s = sourcePlanSummary(rows)
	if s.Total != 3 || s.Usable != 3 || s.Pending != 0 {
		t.Fatal("first-use progress must follow source plan changes", s)
	}
}
