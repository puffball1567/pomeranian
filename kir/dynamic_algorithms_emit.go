package kir

import (
	"fmt"
	"strings"
)

// Snapshot input before evaluating the callback environment and eager seed.
// Element locals materialize vector<bool> proxies as ordinary typed values.
func emitCPPDynamicAlgorithm(e Expression, args []string, callbackArity ...int) string {
	if e.Op == "array-flatMap" {
		return emitCPPDynamicFlatMap(e, args, callbackArity...)
	}
	if e.Op == "array-toSorted" || e.Op == "array-toSortedBy" {
		return emitCPPDynamicSort(e, args, callbackArity...)
	}
	if e.Op == "array-filter" || isArrayFind(e.Op) {
		return emitCPPDynamicSelection(e, args, callbackArity...)
	}
	var out strings.Builder
	arity := arrayAlgorithmArity(e.Op)
	captures := len(args) - arity
	parameterCount := arrayCallbackParameterCount(e, callbackArity)
	element, _ := DynamicArrayInfo(e.Arguments[0].Type)
	fmt.Fprintf(&out, "([&]() noexcept -> %s { const auto kir_algo_input = %s; const auto kir_algo_callback = %s; ", cppType(e.Type), args[0], args[1])
	var callArgs []string
	for i, capture := range args[arity:] {
		name := fmt.Sprintf("kir_algo_capture_%d", i)
		fmt.Fprintf(&out, "const auto %s = %s; ", name, capture)
		callArgs = append(callArgs, name)
	}
	if arity == 3 {
		fmt.Fprintf(&out, "%s kir_algo_result = %s; ", cppType(e.Type), args[2])
		callArgs = append(callArgs, "kir_algo_result")
	} else if e.Op == "array-map" {
		fmt.Fprintf(&out, "%s kir_algo_result{}; kir_algo_result.reserve(kir_algo_input.size()); ", cppType(e.Type))
	} else if e.Op == "array-countIf" {
		out.WriteString("std::int64_t kir_algo_result = 0; ")
	}
	callArgs = append(callArgs, "kir_algo_value")
	base := 1
	if arity == 3 {
		base = 2
	}
	indexed := parameterCount == captures+base+1
	if indexed {
		callArgs = append(callArgs, "static_cast<std::int64_t>(kir_algo_index)")
	}
	call := "kir_algo_callback(" + strings.Join(callArgs, ", ") + ")"
	position := indexed || e.Op == "array-findIndex" || e.Op == "array-findLastIndex"
	if e.Op == "array-findLastIndex" || e.Op == "array-reduceRight" {
		if position {
			out.WriteString("std::size_t kir_algo_index = kir_algo_input.size(); ")
		}
		out.WriteString("for (auto kir_algo_item = kir_algo_input.crbegin(); kir_algo_item != kir_algo_input.crend(); ++kir_algo_item) { ")
		if position {
			out.WriteString("--kir_algo_index; ")
		}
	} else {
		if position {
			out.WriteString("std::size_t kir_algo_index = 0; ")
		}
		out.WriteString("for (auto kir_algo_item = kir_algo_input.cbegin(); kir_algo_item != kir_algo_input.cend(); ++kir_algo_item")
		if position {
			out.WriteString(", ++kir_algo_index")
		}
		out.WriteString(") { ")
	}
	fmt.Fprintf(&out, "const %s kir_algo_value = *kir_algo_item; ", cppType(element))
	switch e.Op {
	case "array-map":
		out.WriteString("kir_algo_result.push_back(" + call + "); ")
	case "array-forEach":
		out.WriteString(call + "; ")
	case "array-reduce", "array-reduceRight":
		out.WriteString("kir_algo_result = " + call + "; ")
	case "array-every":
		out.WriteString("if (!" + call + ") return false; ")
	case "array-some":
		out.WriteString("if (" + call + ") return true; ")
	case "array-findIndex", "array-findLastIndex":
		out.WriteString("if (" + call + ") return static_cast<std::int64_t>(kir_algo_index); ")
	case "array-countIf":
		out.WriteString("if (" + call + ") ++kir_algo_result; ")
	}
	out.WriteString("} return ")
	switch e.Op {
	case "array-forEach":
	case "array-every":
		out.WriteString("true")
	case "array-some":
		out.WriteString("false")
	case "array-findIndex", "array-findLastIndex":
		out.WriteString("-1")
	default:
		out.WriteString("kir_algo_result")
	}
	out.WriteString("; }())")
	return out.String()
}
