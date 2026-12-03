package kir

import (
	"fmt"
	"strings"
)

func unzipResult(left, right Type) Type {
	return RecordType([]RecordField{{Name: "left", Type: DynamicArrayType(left)}, {Name: "right", Type: DynamicArrayType(right)}})
}

func validateArrayZip(f Function, e Expression) error {
	arity := 2
	if e.Op == "array-unzip" {
		arity = 1
	}
	if len(e.Arguments) != arity || e.Name != "" || e.Target != "" || e.Value != "" ||
		e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("zip operations require one or two arrays without unrelated metadata")
	}
	left, ok := valueArrayElement(e.Arguments[0].Type)
	if !ok || !genericCopyValueType(f, left) {
		return fmt.Errorf("zip operations require fixed or owning arrays of copyable values")
	}
	if e.Op == "array-unzip" {
		fields, pair := RecordInfo(left)
		if !pair || len(fields) != 2 || left != pairTupleType(fields[0].Type, fields[1].Type) ||
			e.Type != unzipResult(fields[0].Type, fields[1].Type) {
			return fmt.Errorf("unzip requires positional pairs and matching left/right arrays")
		}
		return nil
	}
	right, ok := valueArrayElement(e.Arguments[1].Type)
	if !ok || !genericCopyValueType(f, right) {
		return fmt.Errorf("zip operations require fixed or owning arrays of copyable values")
	}
	want := DynamicArrayType(pairTupleType(left, right))
	if e.Op == "array-zip-exact" {
		want = dynamicArrayResult(want)
	}
	if e.Type != want {
		return fmt.Errorf("zip operation requires a matching array of positional pairs")
	}
	return nil
}

func emitCPPArrayZip(e Expression, args []string) string {
	var out strings.Builder
	result := cppType(e.Type)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", result)
	leftBorrow := stageCPPValueInput(&out, e, 0, "kir_zip_left", args[0])
	if e.Op == "array-unzip" {
		fmt.Fprintf(&out, "%s kir_zip_out{}; kir_zip_out.F0.reserve(kir_zip_left.size()); kir_zip_out.F1.reserve(kir_zip_left.size()); ", result)
		fmt.Fprintf(&out, "for (auto& kir_zip_pair : kir_zip_left) { kir_zip_out.F0.push_back(%s); kir_zip_out.F1.push_back(%s); } return kir_zip_out; }())",
			cppMovePrivateValue("kir_zip_pair.F0", leftBorrow), cppMovePrivateValue("kir_zip_pair.F1", leftBorrow))
		return out.String()
	}

	rightBorrow := stageCPPValueInput(&out, e, 1, "kir_zip_right", args[1])
	fmt.Fprintf(&out, "%s kir_zip_out{}; ", result)
	if e.Op == "array-zip-exact" {
		out.WriteString("if (kir_zip_left.size() != kir_zip_right.size()) return kir_zip_out; auto& kir_zip_pairs = kir_zip_out.F1; ")
		out.WriteString("const auto kir_zip_count = kir_zip_left.size(); if (kir_zip_count > kir_zip_pairs.max_size()) return kir_zip_out; kir_zip_out.F0 = true; ")
	} else {
		out.WriteString("auto& kir_zip_pairs = kir_zip_out; const auto kir_zip_count = std::min(kir_zip_left.size(), kir_zip_right.size()); ")
	}
	out.WriteString("kir_zip_pairs.reserve(kir_zip_count); auto kir_zip_l = kir_zip_left.begin(); auto kir_zip_r = kir_zip_right.begin(); ")
	left, _ := valueArrayElement(e.Arguments[0].Type)
	right, _ := valueArrayElement(e.Arguments[1].Type)
	fmt.Fprintf(&out, "for (std::size_t kir_zip_i = 0; kir_zip_i < kir_zip_count; ++kir_zip_i, ++kir_zip_l, ++kir_zip_r) { kir_zip_pairs.push_back(%s{%s, %s}); } return kir_zip_out; }())",
		cppType(pairTupleType(left, right)), cppMovePrivateValue("*kir_zip_l", leftBorrow), cppMovePrivateValue("*kir_zip_r", rightBorrow))
	return out.String()
}
