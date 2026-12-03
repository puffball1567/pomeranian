package kir

import (
	"fmt"
	"strconv"
)

func arrayBuildBound(e Expression) (uint64, error) {
	n, err := strconv.ParseUint(e.Value, 10, 64)
	if e.Op != "constant" || e.Type != TypeI64 || err != nil || n > 4096 || strconv.FormatUint(n, 10) != e.Value {
		return 0, fmt.Errorf("array bound requires a canonical int64 constant in 0..4096")
	}
	return n, nil
}

func validateArrayBuild(e Expression) error {
	repeat := e.Op == "array-repeat"
	arity := 3
	if repeat {
		arity = 2
	}
	if len(e.Arguments) != arity {
		return fmt.Errorf("array builder argument count mismatch")
	}
	length, element, ok := ArrayInfo(e.Type)
	if !ok || length > 4096 {
		return fmt.Errorf("array builder requires a bounded fixed-array result")
	}
	first, err := arrayBuildBound(e.Arguments[1])
	if err != nil {
		return err
	}
	if repeat {
		if first != length || e.Arguments[0].Type != element {
			return fmt.Errorf("repeat result shape/type mismatch")
		}
	} else {
		n, t, ok := ArrayInfo(e.Arguments[0].Type)
		if !ok || t != element {
			return fmt.Errorf("slice element mismatch")
		}
		last, err := arrayBuildBound(e.Arguments[2])
		if err != nil {
			return err
		}
		if first > last || last > n || last-first != length {
			return fmt.Errorf("slice bounds/result length mismatch")
		}
	}
	if e.Name != "" || e.Operator != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array builder cannot carry unrelated metadata")
	}
	return nil
}

func emitCPPArrayBuild(e Expression, args []string) string {
	// Every output element is assigned before it can be read. Default-initialize
	// class elements, but do not zero scalar storage only to overwrite it; large
	// value-initialized arrays can introduce a freestanding memset dependency.
	prefix := "([&]() noexcept -> " + cppType(e.Type) + " { " + cppArrayReadBinding(e, 0) + " kir_build_input = " + args[0] + "; " + cppType(e.Type) + " kir_build_result; "
	if e.Op == "array-repeat" {
		return prefix + "kir_build_result.fill(kir_build_input); return kir_build_result; }())"
	}
	return prefix + "for (std::size_t kir_build_index = 0; kir_build_index < kir_build_result.size(); ++kir_build_index) { kir_build_result[kir_build_index] = kir_build_input[kir_build_index + " + e.Arguments[1].Value + "]; } return kir_build_result; }())"
}
