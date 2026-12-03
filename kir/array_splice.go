package kir

import (
	"fmt"
	"strings"
)

func validateArraySplice(e Expression) error {
	if len(e.Arguments) < 3 || len(e.Arguments) > 67 {
		return fmt.Errorf("array splice requires an array, start, delete count and at most 64 inserted values")
	}
	n, element, ok := ArrayInfo(e.Arguments[0].Type)
	length, resultElement, resultOK := ArrayInfo(e.Type)
	if !ok || !resultOK || n > 4096 || length > 4096 || element != resultElement {
		return fmt.Errorf("array splice requires matching bounded source/result element types")
	}
	start, err := arrayBuildBound(e.Arguments[1])
	if err != nil {
		return err
	}
	removed, err := arrayBuildBound(e.Arguments[2])
	if err != nil {
		return err
	}
	if start > n || removed > n-start || length != n-removed+uint64(len(e.Arguments)-3) {
		return fmt.Errorf("array splice bounds/result shape mismatch")
	}
	for _, inserted := range e.Arguments[3:] {
		if inserted.Type != element {
			return fmt.Errorf("array splice inserted element type mismatch")
		}
	}
	if e.Name != "" || e.Operator != "" || e.Target != "" || e.Value != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("array splice carries unrelated metadata")
	}
	return nil
}

func emitCPPArraySplice(e Expression, args []string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_splice_source = %s; ", cppType(e.Type), args[0])
	// Stage every insertion before writing output, even when all source elements
	// are removed. Bounds are validated canonical constants, not runtime calls.
	for i, value := range args[3:] {
		fmt.Fprintf(&out, "const auto kir_splice_insert_%d = %s; ", i, value)
	}
	fmt.Fprintf(&out, "%s kir_splice_result; ", cppType(e.Type))
	start, _ := arrayBuildBound(e.Arguments[1])
	removed, _ := arrayBuildBound(e.Arguments[2])
	inserted := len(args) - 3
	if start > 0 {
		fmt.Fprintf(&out, "for (std::size_t kir_splice_i = 0; kir_splice_i < %d; ++kir_splice_i) { kir_splice_result[kir_splice_i] = kir_splice_source[kir_splice_i]; } ", start)
	}
	for i := 0; i < inserted; i++ {
		fmt.Fprintf(&out, "kir_splice_result[%d] = kir_splice_insert_%d; ", int(start)+i, i)
	}
	fmt.Fprintf(&out, "for (std::size_t kir_splice_i = %d; kir_splice_i < kir_splice_source.size(); ++kir_splice_i) { kir_splice_result[kir_splice_i - %d + %d] = kir_splice_source[kir_splice_i]; } return kir_splice_result; }())", start+removed, removed, inserted)
	return out.String()
}
