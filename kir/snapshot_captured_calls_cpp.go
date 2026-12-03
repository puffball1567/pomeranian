package kir

import (
	"fmt"
	"strings"
)

// Stable receiver roots remain references. Independent values and fresh owners
// finish in argument order; projected fields are selected only afterwards.
func emitCPPSnapshotCapturedCall(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	var body strings.Builder
	fmt.Fprintf(&body, "([&]() -> %s { ", cppType(e.Type))
	args, actuals, fields, err := emitCPPSnapshotOperands(e, 0, &body, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	operation := e
	operation.Arguments = actuals
	body.WriteString(fields)
	call, err := emitCPPExpressionOperation(operation, bindings, functions, args)
	if err != nil {
		return "", err
	}
	body.WriteString("return " + call + "; }())")
	return body.String(), nil
}
