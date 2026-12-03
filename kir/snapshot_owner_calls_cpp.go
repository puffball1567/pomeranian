package kir

import (
	"fmt"
	"strings"
)

func emitCPPSnapshotOwnerCall(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	if snapshotCapturedCall(e, functions) {
		return emitCPPSnapshotCapturedCall(e, bindings, functions, effects)
	}
	var body strings.Builder
	// Source-error validation forbids escaping errors from these owner receivers.
	// Leave the lambda throwable so nested argument evaluation retains its effects.
	fmt.Fprintf(&body, "([&]() -> %s { ", cppType(e.Type))
	receiver, err := emitCPPExpressionWithEffects(e.Arguments[0], bindings, functions, effects)
	if err != nil {
		return "", err
	}
	if e.Arguments[0].Op == "variable" {
		body.WriteString("auto& kir_receiver = " + receiver + "; ")
	} else {
		body.WriteString("auto kir_receiver = " + receiver + "; ")
	}
	args, actuals, fields, err := emitCPPSnapshotOperands(e, 1, &body, bindings, functions, effects)
	if err != nil {
		return "", err
	}
	operation := e
	operation.Arguments = actuals
	operation.Arguments[0] = Expression{Op: "variable", Name: "@kir_receiver", Type: e.Arguments[0].Type}
	args[0] = "kir_receiver"
	body.WriteString(fields)
	call, err := emitCPPExpressionOperation(operation, bindings, functions, args)
	if err != nil {
		return "", err
	}
	body.WriteString("return " + call + "; }())")
	return body.String(), nil
}
