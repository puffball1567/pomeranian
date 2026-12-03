package kir

import (
	"fmt"
	"strings"
)

// A temporary bounded owner can make destructor timing observable through the
// next allocation. Materialize each array element's independent value in its
// own full expression instead of relying on native aggregate temporaries.
func hasTemporaryBoundedOwner(e Expression) bool {
	if isBoundedBox(e.Type) && e.Op != "variable" {
		return true
	}
	for _, a := range e.Arguments {
		if hasTemporaryBoundedOwner(a) {
			return true
		}
	}
	return false
}

func emitCPPBoundedObservationArray(e Expression, arguments []string) string {
	var out strings.Builder
	_, element, _ := ArrayInfo(e.Type)
	fmt.Fprintf(&out, "([&]() -> %s { ", cppType(e.Type))
	values := make([]string, len(arguments))
	for i, a := range arguments {
		name := fmt.Sprintf("kir_element_%d", i)
		fmt.Fprintf(&out, "%s %s = %s; ", cppType(element), name, cppCoerce(element, e.Arguments[i].Type, a))
		values[i] = "std::move(" + name + ")"
	}
	fmt.Fprintf(&out, "return %s{{%s}}; }())", cppType(e.Type), strings.Join(values, ", "))
	return out.String()
}
