package kir

import "strings"

func emitGoSwitch(function Function, statement Statement, bindings map[string]string, bindingTypes map[string]Type, functions map[string]Function, localIndex *int, indent int) (string, error) {
	subject, err := emitGoExpression(*statement.Value, bindings, functions)
	if err != nil {
		return "", err
	}
	var output strings.Builder
	padding := strings.Repeat("\t", indent)
	output.WriteString(padding + "switch " + subject + " {\n")
	for _, c := range statement.Cases {
		if c.Default {
			output.WriteString(padding + "default:\n")
		} else {
			values := make([]string, len(c.Values))
			for i, value := range c.Values {
				code, err := emitGoExpression(value, bindings, functions)
				if err != nil {
					return "", err
				}
				values[i] = goCoerce(statement.Value.Type, value.Type, code)
			}
			output.WriteString(padding + "case " + strings.Join(values, ", ") + ":\n")
		}
		body, err := emitGoStatements(function, c.Body, copyNames(bindings), copyTypes(bindingTypes), functions, localIndex, indent+1)
		if err != nil {
			return "", err
		}
		output.WriteString(body)
		if c.Fallthrough {
			output.WriteString(padding + "\tfallthrough\n")
		}
	}
	output.WriteString(padding + "}\n")
	return output.String(), nil
}
