package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPSurfaceCorrespondence(t *testing.T) {
	root, err := moduleRoot()
	if err != nil {
		t.Fatal(err)
	}
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != 4 || len(r.Rows) != 55 || len(r.Summary) != 2 || r.Fingerprint != "9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5" {
		t.Fatal("review versioned correspondence denominator change", r.Version, len(r.Rows), r.Summary, r.Fingerprint)
	}
	if r.Summary[0] != (cppSurfaceSummary{Layer: "low-level", Supported: 6, Partial: 24, Unsupported: 7}) || r.Summary[1] != (cppSurfaceSummary{Layer: "high-level", Partial: 18}) {
		t.Fatal("review scope/status change", r.Summary)
	}
	if r.SourcePlan != (cppSourcePlanSummary{Inventory: "cpp-source-capability-plan", CatalogVersion: 1, Total: 48, Usable: 48, Supported: 2, Partial: 46}) {
		t.Fatal("source plan must retain its own reach denominator", r.SourcePlan)
	}
	if len(r.Excluded) != 3 || len(r.Unenumerated) != 1 {
		t.Fatal("language/runtime boundary missing")
	}
	previous := r.PreviousCatalog
	if previous == nil || previous.Version != 3 || previous.Total != len(r.Rows) {
		t.Fatal("missing correspondence comparison baseline", previous)
	}
	priorRows := append([]cppSurfaceRow(nil), r.Rows...)
	for i := range priorRows {
		if priorRows[i].ID == "namespaces" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != previous.Fingerprint {
		t.Fatal("namespace spelling changed unrelated version 3 goals")
	}
	for i := range priorRows {
		if priorRows[i].ID == "operator-overloads" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion2Baseline().Fingerprint {
		t.Fatal("historical version 2 denominator changed")
	}
	for i := range priorRows {
		if priorRows[i].ID == "enums" {
			priorRows[i].Source = "Not specified"
		}
	}
	if cppSurfaceFingerprint(priorRows) != cppSurfaceVersion1Baseline().Fingerprint {
		t.Fatal("historical version 1 denominator changed")
	}
	if previous.Summary[0] != (cppSurfaceSummary{Layer: "low-level", Supported: 6, Partial: 23, Unsupported: 8}) {
		t.Fatal("incorrect previous baseline", previous.Summary)
	}

	for _, scope := range r.Excluded {
		if bytes.Contains([]byte(scope), []byte("C++")) {
			t.Fatal("C++ inventory gap misclassified as an excluded language capability")
		}
	}
	data, err := formatCPPSurface("json", r)
	if err != nil {
		t.Fatal(err)
	}
	var decoded cppSurfaceReport
	if err := json.Unmarshal(data, &decoded); err != nil || cppSurfaceFingerprint(decoded.Rows) != r.Fingerprint || len(decoded.Excluded) != 3 || len(decoded.Unenumerated) != 1 || decoded.SourcePlan != r.SourcePlan || decoded.PreviousCatalog == nil || decoded.PreviousCatalog.Fingerprint != previous.Fingerprint {
		t.Fatal("surface JSON lost semantic goals", err)
	}
	// Progress and evidence can improve without redefining the completed goal.
	changed := append([]cppSurfaceRow(nil), r.Rows...)
	changed[0].Status, changed[0].CurrentScope, changed[0].Evidence = syntaxPartial, "new evidence", nil
	if cppSurfaceFingerprint(changed) != r.Fingerprint {
		t.Fatal("status/evidence changed the denominator")
	}
	changed[0].Acceptance += "changed goal"
	if cppSurfaceFingerprint(changed) == r.Fingerprint {
		t.Fatal("semantic goal change did not alter fingerprint")
	}
	markdown, err := formatCPPSurface("markdown", r)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join(root, "docs/cpp-pomeranian-correspondence.md"))
	if err != nil || !bytes.Equal(markdown, saved) {
		t.Fatal("regenerate docs/cpp-pomeranian-correspondence.md using -surface-only", err)
	}
	if bytes.Contains(markdown, []byte("%")) || !bytes.Contains(markdown, []byte("Node.js/npm")) {
		t.Fatal("invented aggregate percentage or missing npm exclusion")
	}
	for _, required := range []string{
		"Original source capability plan", "48 / 48 | 2 | 46 | 0",
		"Selected C++ correspondence: low-level", "30 / 37 | 6 | 24 | 7",
		"Selected C++ correspondence: high-level", "18 / 18 | 0 | 18 | 0",
		"not a historical before/after comparison",
	} {
		if !bytes.Contains(markdown, []byte(required)) {
			t.Fatal("ambiguous progress inventory", required)
		}
	}
	if _, err := formatCPPSurface("unknown", r); err == nil {
		t.Fatal("unsupported format accepted")
	}
}

func TestCPPSurfaceRejectsUnfoundedMappings(t *testing.T) {
	root, _ := moduleRoot()
	r, err := collectCPPSurface(root)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func([]cppSurfaceRow){
		"layer":            func(rows []cppSurfaceRow) { rows[0].Layer = "unknown" },
		"duplicate":        func(rows []cppSurfaceRow) { rows[1].ID = rows[0].ID },
		"target":           func(rows []cppSurfaceRow) { rows[0].Acceptance = "" },
		"source spelling":  func(rows []cppSurfaceRow) { rows[0].Source = "" },
		"missing evidence": func(rows []cppSurfaceRow) { rows[0].Evidence = nil },
		"retained bridge credit": func(rows []cppSurfaceRow) {
			rows[0].Evidence = []backendEvidence{{"integration/kinmokusei/bridge_test.go", "TestSourceBridgeNativeDifferential"}}
		},
		"missing declaration": func(rows []cppSurfaceRow) {
			rows[0].Evidence = []backendEvidence{{"internal/cppfrontendtest/boolean_scope_test.go", "TestMissingDeclaration"}}
		},
		"unsupported complete": func(rows []cppSurfaceRow) { rows[0].Status = syntaxUnsupported },
	} {
		t.Run(name, func(t *testing.T) {
			rows := append([]cppSurfaceRow(nil), r.Rows...)
			change(rows)
			if validateCPPSurface(root, rows) == nil {
				t.Fatal("unfounded mapping accepted")
			}
		})
	}
}
