package kir

import (
	"fmt"
	"strings"
)

func validateOptionalCall(e Expression, functions map[string]Function) error {
	if e.Type != TypeVoid || len(e.Arguments) == 0 || e.Name != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" {
		return fmt.Errorf("optional-call requires a discarded callable invocation")
	}
	_, result, ok := FunctionInfo(e.Arguments[0].Type)
	if !ok {
		return fmt.Errorf("optional-call requires a concrete callable")
	}
	ordinary := e
	ordinary.Op = "indirect-call"
	ordinary.Type = result
	return validateFunctionValue(ordinary, functions)
}

func emitCPPOptionalCall(e Expression, bindings map[string]string, functions map[string]Function, effects map[string]bool) (string, error) {
	callee, err := emitCPPExpressionWithEffects(e.Arguments[0], bindings, functions, effects)
	if err != nil {
		return "", err
	}
	local := make(map[string]string, len(bindings)+1)
	for k, v := range bindings {
		local[k] = v
	}
	key := "$optional_callee"
	for {
		if _, exists := local[key]; !exists {
			break
		}
		key += "_"
	}
	local[key] = "kir_optional_callee"
	ordinary := e
	ordinary.Op = "indirect-call"
	_, ordinary.Type, _ = FunctionInfo(e.Arguments[0].Type)
	ordinary.Arguments = append([]Expression(nil), e.Arguments...)
	ordinary.Arguments[0] = Expression{Op: "variable", Name: key, Type: e.Arguments[0].Type}
	invocation, err := emitCPPExpressionWithEffects(ordinary, local, functions, effects)
	if err != nil {
		return "", err
	}
	return "([&]() noexcept -> void { auto kir_optional_callee = " + callee + "; if (kir_optional_callee == nullptr) return; static_cast<void>(" + invocation + "); }())", nil
}

func emitGoOptionalCall(e Expression, args []string) string {
	parameters, _, _ := FunctionInfo(e.Arguments[0].Type)
	actuals := make([]string, len(parameters))
	for i, p := range parameters {
		actuals[i] = goCoerce(p, e.Arguments[i+1].Type, args[i+1])
	}
	return "func() { kirOptional := " + args[0] + "; if kirOptional != nil { kirOptional(" + strings.Join(actuals, ", ") + ") } }()"
}
