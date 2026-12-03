package kir

import "fmt"

func validateArrayCopy(e Expression) error {
	arity := 1
	if e.Op == "array-with" {
		arity = 3
	}
	n, element, ok := ArrayInfo(e.Type)
	if !ok || n > 4096 || len(e.Arguments) != arity || e.Arguments[0].Type != e.Type {
		return fmt.Errorf("array copy requires matching bounded source/result shapes")
	}
	if e.Op == "array-with" {
		bits, _ := integerTypeWidth(e.Arguments[1].Type)
		if bits == 0 || e.Arguments[2].Type != element {
			return fmt.Errorf("array replacement index/element type mismatch")
		}
		if err := validateArrayIndex(n, e.Arguments[1]); err != nil {
			return err
		}
	}
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array copy carries unrelated metadata")
	}
	return nil
}

func emitCPPArrayCopy(e Expression, args []string) string {
	prefix := "([&]() noexcept -> " + cppType(e.Type) + " { auto kir_copy_result = " + args[0] + "; "
	if e.Op == "array-with" {
		// Stage all arguments before bounds checking, including the replacement.
		return prefix + "const auto kir_copy_index = " + args[1] + "; const auto kir_copy_value = " + args[2] + "; kir_array_at(kir_copy_result, kir_copy_index) = kir_copy_value; return kir_copy_result; }())"
	}
	return prefix + "for (std::size_t kir_copy_i = 0; kir_copy_i < kir_copy_result.size() / 2; ++kir_copy_i) { const auto kir_copy_j = kir_copy_result.size() - 1 - kir_copy_i; auto kir_copy_value = kir_copy_result[kir_copy_i]; kir_copy_result[kir_copy_i] = kir_copy_result[kir_copy_j]; kir_copy_result[kir_copy_j] = kir_copy_value; } return kir_copy_result; }())"
}
