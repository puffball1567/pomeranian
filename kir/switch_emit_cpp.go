package kir

import (
	"fmt"
	"strings"
)

// Native C++ case labels cannot contain runtime expressions. Evaluate the
// subject once, select the first matching case left-to-right, then dispatch
// with a native switch. This preserves break/continue targets and fallthrough
// without adding a synthetic loop or unstructured goto. A string subject owns
// its snapshot and may allocate; it is destroyed on every normal exit path.
func emitCPPSwitch(function Function, statement Statement, bindings map[string]string, bindingTypes map[string]Type, functions map[string]Function, localIndex *int, indent int, effects map[string]bool, proof cppContractProof) (string, error) {
	reads := cppContractReads(bindings, bindingTypes, proof.writes)
	subject, err := emitCPPExpressionWithEffects(*statement.Value, reads, functions, effects)
	if err != nil {
		return "", err
	}
	valueName := fmt.Sprintf("kir_switch_value%d", *localIndex)
	caseName := fmt.Sprintf("kir_switch_case%d", *localIndex)
	*localIndex++
	var output strings.Builder
	padding := strings.Repeat("  ", indent)
	inner := padding + "  "
	output.WriteString(padding + "{\n")
	output.WriteString(inner + "[[maybe_unused]] const " + cppType(statement.Value.Type) + " " + valueName + " = " + subject + ";\n")
	output.WriteString(inner + "int " + caseName + " = -1;\n")
	first := true
	for i, c := range statement.Cases {
		if c.Default {
			continue
		}
		checks := make([]string, len(c.Values))
		for j, value := range c.Values {
			code, err := emitCPPExpressionWithEffects(value, reads, functions, effects)
			if err != nil {
				return "", err
			}
			checks[j] = "(" + valueName + " == " + cppCoerce(statement.Value.Type, value.Type, code) + ")"
		}
		prefix := "if"
		if !first {
			prefix = "else if"
		}
		first = false
		fmt.Fprintf(&output, "%s%s (%s) %s = %d;\n", inner, prefix, strings.Join(checks, " || "), caseName, i)
	}
	output.WriteString(inner + "switch (" + caseName + ") {\n")
	for i, c := range statement.Cases {
		label := fmt.Sprintf("case %d", i)
		if c.Default {
			label = "default"
		}
		output.WriteString(inner + label + ": {\n")
		body, err := emitCPPStatements(function, c.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+2, effects, proof)
		if err != nil {
			return "", err
		}
		output.WriteString(body)
		if !c.Fallthrough && blockExits(c.Body)&exitNext != 0 {
			output.WriteString(inner + "  break;\n")
		}
		output.WriteString(inner + "}\n")
		if c.Fallthrough {
			output.WriteString(inner + "[[fallthrough]];\n")
		}
	}
	output.WriteString(inner + "}\n" + padding + "}\n")
	return output.String(), nil
}
