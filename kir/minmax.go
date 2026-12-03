package kir

import (
	"fmt"
	"strings"
)

func validateMinMax(e Expression) error {
	return validateFunctionMinMax(Function{}, e)
}

func validateFunctionMinMax(function Function, e Expression) error {
	if e.Operator != "min" && e.Operator != "max" || !satisfiesTypeParameterConstraint(function, e.Type, "number") || len(e.Arguments) == 0 {
		return fmt.Errorf("minmax requires min/max, a fixed-width numeric result and at least one operand")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("minmax cannot carry unrelated metadata")
	}
	for _, arg := range e.Arguments {
		if _, parameter := parameterTypeName(e.Type); parameter {
			if arg.Type != e.Type || arg.Op == "constant" || !checkedSequenceArgument(arg, false, true) {
				return fmt.Errorf("generic minmax requires matching typed copyable operands")
			}
			continue
		}
		if isFloating(e.Type) {
			// Only the scalar result is staged. Nested checked calls retain their
			// own borrow/consume modes; no owner or reference is copied here.
			if arg.Type != e.Type {
				return fmt.Errorf("floating minmax requires matching operand widths")
			}
			if arg.Op == "constant" {
				if _, err := floatingConstant(e.Type, arg.Value); err != nil {
					return err
				}
			}
			continue
		}
		if !assignable(e.Type, arg.Type) || !scalarSequenceArgument(arg) {
			return fmt.Errorf("minmax requires matching concrete value operands")
		}
		if arg.Op == "constant" {
			if err := validateIntegerConstant(e.Type, arg.Value); err != nil {
				return err
			}
		}
	}
	return nil
}

func emitMinMax(e Expression, args []string, cpp bool) string {
	if !cpp {
		for i := range args {
			args[i] = goCoerce(e.Type, e.Arguments[i].Type, args[i])
		}
		return e.Operator + "(" + strings.Join(args, ", ") + ")"
	}
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { %s kir_extremum = %s; ", cppType(e.Type), cppType(e.Type), cppCoerce(e.Type, e.Arguments[0].Type, args[0]))
	op := "<"
	if e.Operator == "max" {
		op = ">"
	}
	for i := 1; i < len(args); i++ {
		fmt.Fprintf(&out, "%s kir_candidate%d = %s; ", cppType(e.Type), i, cppCoerce(e.Type, e.Arguments[i].Type, args[i]))
		_, parameter := parameterTypeName(e.Type)
		if isFloating(e.Type) || parameter {
			fmt.Fprintf(&out, "kir_extremum = kir_float_extremum<%t>(kir_extremum, kir_candidate%d); ", e.Operator == "min", i)
		} else {
			fmt.Fprintf(&out, "if (kir_candidate%d %s kir_extremum) kir_extremum = kir_candidate%d; ", i, op, i)
		}
	}
	out.WriteString("return kir_extremum; }())")
	return out.String()
}

func moduleUsesGenericMinMax(module Module) bool {
	found := false
	for _, function := range module.Functions {
		walkStatementExpressions(function.Body, func(e Expression) {
			_, parameter := parameterTypeName(e.Type)
			found = found || e.Op == "minmax" && parameter
		})
	}
	return found
}
