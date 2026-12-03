package kir

import (
	"fmt"
	"strings"
)

// Stage fields in source order, then initialize every native field directly.
// No default/null owner or partially initialized native record is introduced.
func emitCPPOwnedRecord(e Expression, arguments []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	fields, _ := RecordInfo(e.Type)
	values := make([]string, len(fields))
	for i, name := range e.Fields {
		slot, fieldType, _ := RecordFieldInfo(e.Type, name)
		value := cppCoerce(fieldType, e.Arguments[i].Type, arguments[i])
		if isMoveOnly(fieldType) && e.Arguments[i].Op == "variable" {
			// Alias validation forbids another field from observing or changing
			// this source owner. Retain its identity until the final aggregate
			// initialization so it transfers directly into its destination.
			fmt.Fprintf(&out, "auto& kir_field_%d = %s; ", i, value)
		} else {
			// A typed KIR constant's native literal can have a wider deduced type.
			// Preserve the field type before aggregate initialization forbids narrowing.
			fmt.Fprintf(&out, "%s kir_field_%d = %s; ", cppType(fieldType), i, value)
		}
		values[slot] = fmt.Sprintf("std::move(kir_field_%d)", i)
	}
	fmt.Fprintf(&out, "return %s{%s}; }())", cppType(e.Type), strings.Join(values, ", "))
	return out.String()
}
