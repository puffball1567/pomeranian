package main

import (
	"encoding/json"
	"testing"
)

func TestCPPSourceProgressMilestones(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	rows := cppArrayMilestones()
	if err := validateCPPSourceMilestones(root, rows); err != nil {
		t.Fatal(err)
	}
	p := summarizeBackend("array-milestones-v1", rows)
	if p.Total != 8 || p.Supported != 8 || p.Unsupported != 0 || p.Partial != 0 {
		t.Fatalf("review milestone changes: %+v", p)
	}
	want := []string{"array-basics", "array-nesting", "array-aliases", "array-equality", "array-for-of", "array-logical-updates", "array-destructuring", "array-indexed-iteration"}
	for i, r := range rows {
		if r.ID != want[i] {
			t.Fatal("version 1 denominator drift")
		}
	}
	rows[0].Evidence[0].Test = "TestMissingMilestoneEvidence"
	if validateCPPSourceMilestones(root, rows) == nil {
		t.Fatal("accepted missing milestone evidence")
	}
	for _, invalid := range []string{"source", "implementation", "evidence"} {
		rows = cppArrayMilestones()
		switch invalid {
		case "source":
			rows[0].SourceStatus = syntaxUnsupported
		case "implementation":
			rows[0].Implementation = []string{"kir/array.go"}
		case "evidence":
			rows[0].Evidence[0].Path = "kir/array_test.go"
		}
		if validateCPPSourceMilestones(root, rows) == nil {
			t.Fatalf("accepted invalid milestone %s", invalid)
		}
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
		Milestones backendTargetProgress `json:"arrayMilestonesV1"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Milestones.Total != 8 || decoded.Milestones.Supported != 8 {
		t.Fatal("incorrect JSON milestone counts")
	}
	for _, row := range decoded.Milestones.Capabilities {
		if row.SourceStatus != row.Status {
			t.Fatal("misreported source availability")
		}
	}
}
