package kir

import "fmt"

func validateSaturatingArithmetic(e Expression) error {
	return validateFunctionSaturatingArithmetic(Function{}, e)
}

func validateFunctionSaturatingArithmetic(function Function, e Expression) error {
	integer := isRuntimeInteger(e.Type) || integerParameterConstraint(typeParameterConstraint(function, e.Type))
	if !integer || len(e.Arguments) != 2 || e.Arguments[0].Type != e.Type || e.Arguments[1].Type != e.Type {
		return fmt.Errorf("saturating arithmetic requires two matching integer operands and result")
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("saturating arithmetic carries unrelated metadata")
	}
	return nil
}

func emitCPPSaturatingArithmetic(e Expression, args []string) string {
	op := map[string]string{"saturating-add": "add", "saturating-sub": "sub", "saturating-mul": "mul"}[e.Op]
	_, signed := integerTypeWidth(e.Type)
	typ := cppType(e.Type)
	minimum := "std::numeric_limits<" + typ + ">::min()"
	maximum := "std::numeric_limits<" + typ + ">::max()"
	bound := maximum
	if signed {
		negative := "kir_sat_left < 0"
		if e.Op == "saturating-mul" {
			negative = "((kir_sat_left < 0) != (kir_sat_right < 0))"
		}
		bound = "(" + negative + ") ? " + minimum + " : " + maximum
	} else if e.Op == "saturating-sub" {
		bound = minimum
	}
	if _, parameter := parameterTypeName(e.Type); parameter {
		negative := "kir_sat_left < 0"
		if e.Op == "saturating-mul" {
			negative = "((kir_sat_left < 0) != (kir_sat_right < 0))"
		}
		unsignedBound := maximum
		if e.Op == "saturating-sub" {
			unsignedBound = minimum
		}
		bound = "([&]() noexcept -> " + typ + " { if constexpr (std::is_signed_v<" + typ + ">) return (" + negative + ") ? " + minimum + " : " + maximum + "; else return " + unsignedBound + "; }())"
	}
	// Overflow is checked before selecting a bound; no overflowing signed
	// arithmetic is evaluated in the C++ abstract machine.
	return fmt.Sprintf("([&]() noexcept -> %s { const auto kir_sat_left = %s; const auto kir_sat_right = %s; %s kir_sat_result{}; if (__builtin_%s_overflow(kir_sat_left, kir_sat_right, &kir_sat_result)) return %s; return kir_sat_result; }())", typ, args[0], args[1], typ, op, bound)
}
