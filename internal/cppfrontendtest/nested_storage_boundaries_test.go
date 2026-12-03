package cppfrontendtest

import (
	"encoding/json"
	"os"
	"testing"
)

// Keep the compact-type, resource and closure boundary inputs reviewable apart
// from the larger value matrix. Expected diagnostics come from the ordinary
// compiler and must be identical under each available memory tool.
func TestCPPFrontendNestedStorageBoundaries(t *testing.T) {
	data, err := os.ReadFile("testdata/nested_storage_boundaries.json")
	if err != nil {
		t.Fatal(err)
	}
	var inputs []struct {
		Source string `json:"source"`
		Reject bool   `json:"reject"`
	}
	if err := json.Unmarshal(data, &inputs); err != nil {
		t.Fatal(err)
	}
	if len(inputs) == 0 {
		t.Fatal("missing nested-storage boundary inputs")
	}
	var cases []compilerMemoryCase
	accepted := 0
	for _, input := range inputs {
		cases = append(cases, compilerMemoryCase{input.Source, input.Reject})
		if !input.Reject {
			accepted++
		}
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d compact-type, splice, capability, concrete comparison and capturing-callable boundary inputs: %d accepted, %d normally rejected", len(cases), accepted, len(cases)-accepted)
}
