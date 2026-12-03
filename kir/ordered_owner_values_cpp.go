package kir

import (
	"fmt"
	"strings"
)

func emitCPPOrderedOwnerValue(e Expression, arguments []string) (string, error) {
	var out strings.Builder
	// A user call may throw. Retain ordinary unwinding rather than imposing
	// noexcept on this compiler-generated value-sequencing expression.
	out.WriteString("([&]() -> " + cppType(e.Type) + " { ")
	for i, value := range arguments {
		name := fmt.Sprintf("kir_ordered%d", i)
		fmt.Fprintf(&out, "auto %s = %s; ", name, value)
		arguments[i] = "std::move(" + name + ")"
	}
	value, err := emitCPPExpressionOperation(e, nil, nil, arguments)
	if err != nil {
		return "", err
	}
	out.WriteString("return " + value + "; }())")
	return out.String(), nil
}
