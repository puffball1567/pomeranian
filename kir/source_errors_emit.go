package kir

import (
	"fmt"
	"strings"
)

func emitCPPTry(function Function, s Statement, bindings map[string]string, types map[string]Type, functions map[string]Function, index *int, indent int, effects map[string]bool, proof cppContractProof) (string, error) {
	body, err := emitCPPStatements(function, s.Body, copyNames(bindings), copyTypes(types), functions, index, indent+1, effects, proof)
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("l%d", *index)
	*index++
	caught := fmt.Sprintf("kir_caught_%d", *index)
	handlerNames, handlerTypes := copyNames(bindings), copyTypes(types)
	handlerNames[s.Name], handlerTypes[s.Name] = name, TypeI64
	handler, err := emitCPPStatements(function, s.Else, handlerNames, handlerTypes, functions, index, indent+1, effects, proof)
	if err != nil {
		return "", err
	}
	padding := strings.Repeat("  ", indent)
	return padding + "try {\n" + body + padding + "} catch (const kir_source_error& " + caught + ") {\n" + padding + "  [[maybe_unused]] std::int64_t " + name + " = " + caught + ".value;\n" + handler + padding + "}\n", nil
}
