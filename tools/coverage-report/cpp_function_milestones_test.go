package main

import (
	"encoding/json"
	"testing"
)

func TestCPPSourceProgressFunctionMilestones(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	rows := cppFunctionMilestones()
	if err := validateCPPSourceMilestones(root, rows); err != nil {
		t.Fatal(err)
	}
	p := summarizeBackend("function-milestones-v1", rows)
	if p.Total != 8 || p.Supported != 7 || p.Unsupported != 0 || p.Partial != 1 {
		t.Fatal("review function milestone counts")
	}
	want := []string{"function-references", "function-callbacks", "function-postfix-calls", "function-arrays", "function-selection", "function-aliases", "function-nullability", "function-captures"}
	for i, row := range rows {
		if row.ID != want[i] {
			t.Fatal("function milestone version drift")
		}
	}
	rows[0].Evidence[0].Test = "TestMissingFunctionEvidence"
	if validateCPPSourceMilestones(root, rows) == nil {
		t.Fatal("accepted missing evidence")
	}
	progress, err := collectCPPSourceProgress(root)
	if err != nil {
		t.Fatal(err)
	}
	data, err := formatCPPSourceProgress("json", progress)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Functions backendTargetProgress `json:"functionMilestonesV1"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Functions.Supported != 7 || decoded.Functions.Total != 8 {
		t.Fatal("incorrect function milestone JSON")
	}
}
