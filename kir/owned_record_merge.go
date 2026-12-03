package kir

import (
	"fmt"
	"strings"
)

func recordMergeHasOwners(e Expression) bool {
	for _, a := range e.Arguments {
		if isOwnedRecord(a.Type) {
			return true
		}
	}
	return false
}

// Snapshot whole segments in source order. Final fields move from their last
// supplying segment; overwritten owners stay in the snapshots and are released
// when this expression finishes. No source-visible partial owner is created.
func emitCPPOwnedRecordMerge(e Expression, arguments []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() -> %s { ", cppType(e.Type))
	sources := map[string]string{}
	for i, a := range e.Arguments {
		value := arguments[i]
		if isOwnedRecord(a.Type) && a.Op == "variable" {
			value = "std::move(" + value + ")"
		}
		fmt.Fprintf(&out, "[[maybe_unused]] auto kir_spread_%d = %s; ", i, value)
		fields, _ := RecordInfo(a.Type)
		for slot, field := range fields {
			sources[field.Name] = fmt.Sprintf("kir_spread_%d.%s", i, recordSlot(slot))
		}
	}
	fields, _ := RecordInfo(e.Type)
	values := make([]string, len(fields))
	for i, field := range fields {
		values[i] = "std::move(" + sources[field.Name] + ")"
	}
	fmt.Fprintf(&out, "return %s{%s}; }())", cppType(e.Type), strings.Join(values, ", "))
	return out.String()
}
