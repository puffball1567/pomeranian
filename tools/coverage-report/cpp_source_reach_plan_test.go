package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCPPSourceReachPlan(t *testing.T) {
	p := summarizeBackend("cpp-source", cppSourceCatalog())
	steps, err := collectCPPSourceReachPlan(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 21 || steps[0].ID != "floating-point" {
		t.Fatal("review reach-plan baseline or first priority")
	}
	waves := map[int]int{}
	for _, step := range steps {
		waves[step.Wave]++
		expected := syntaxUnsupported
		if step.ID == "channels-select" || step.ID == "exceptions-panic" || step.ID == "deferred-cleanup" || step.ID == "cpp-verified-contracts" {
			expected = syntaxPartial
		}
		if step.ID == "floating-point" || step.ID == "slices" || step.ID == "maps" || step.ID == "source-module-imports" || step.ID == "standard-library" || step.ID == "multiple-results" || step.ID == "variadics" || step.ID == "portable-generics" || step.ID == "automatic-ownership" || step.ID == "borrowing-aliases" || step.ID == "pointers-nullability" || step.ID == "cpp-foreign-objects" || step.ID == "cpp-bounded-memory" || step.ID == "complex-values" || step.ID == "shared-weak-references" || step.ID == "interfaces" || step.ID == "tasks-concurrency" {
			expected = syntaxPartial
		}
		if step.Status != expected || step.FirstUse == "" {
			t.Fatalf("review planned/evidence status: %+v", step)
		}
	}
	if waves[1] != 8 || waves[2] != 8 || waves[3] != 5 {
		t.Fatalf("unexpected wave sizes: %v", waves)
	}
	if p.Total != 48 || p.Supported != 2 || p.Partial != 46 || p.ReachPercent != percent(48, 48) {
		t.Fatal("planning granted implementation credit")
	}
	data, err := formatCPPSourceProgress("json", p)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Progress backendTargetProgress `json:"progress"`
		Plan     []cppSourceReachStep  `json:"reachPlanV1"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Plan) != len(steps) || decoded.Progress.ReachPercent != p.ReachPercent {
		t.Fatal("JSON lost the plan or changed the progress")
	}
	for i, step := range steps {
		if decoded.Plan[i] != step {
			t.Fatal("JSON changed a planned acceptance target")
		}
	}
	markdown := formatCPPSourceReachPlan(steps)
	for _, phrase := range []string{"not currently supported", "Koichiro before C++", "Valgrind", "100% complete coverage"} {
		if !strings.Contains(markdown, phrase) {
			t.Fatalf("missing planning/safety distinction %q", phrase)
		}
	}
}

func TestCPPSourceReachPlanTracksEvidenceStatus(t *testing.T) {
	rows := cppSourceCatalog()
	for i := range rows {
		if rows[i].ID == "source-module-imports" {
			rows[i].Status = syntaxUnsupported
		}
	}
	p := summarizeBackend("cpp-source", rows)
	steps, err := collectCPPSourceReachPlan(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 21 || steps[3].Status != syntaxUnsupported || steps[4].Status != syntaxPartial || p.ReachPercent != percent(47, 48) {
		t.Fatal("plan must retain its baseline and track actual catalog status")
	}
	fresh, err := collectCPPSourceReachPlan(summarizeBackend("cpp-source", cppSourceCatalog()))
	if err != nil || fresh[3].Status != syntaxPartial {
		t.Fatal("a report mutated the plan or evidence catalog")
	}
}

func TestCPPSourceReachPlanRejectsCatalogDrift(t *testing.T) {
	for _, change := range []string{"missing-planned-id", "unscheduled-pending-id"} {
		t.Run(change, func(t *testing.T) {
			rows := cppSourceCatalog()
			for i := range rows {
				if change == "missing-planned-id" && rows[i].ID == "floating-point" {
					rows[i].ID = "renamed-float"
				}
				if change == "unscheduled-pending-id" && rows[i].ID == "boolean-values" {
					rows[i].Status = syntaxUnsupported
				}
			}
			p := summarizeBackend("cpp-source", rows)
			if _, err := collectCPPSourceReachPlan(p); err == nil {
				t.Fatal("catalog drift left an unplanned pending goal")
			}
			for _, format := range []string{"json", "markdown"} {
				if _, err := formatCPPSourceProgress(format, p); err == nil {
					t.Fatal("report accepted an inconsistent reach plan")
				}
			}
		})
	}
}
