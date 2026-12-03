package kir

import (
	"fmt"
	"strings"
)

func cppOwnedArrayOperand(e Expression, code string) string {
	if e.Op == "variable" && isMoveOnly(e.Type) {
		return "std::move(" + code + ")"
	}
	return code
}
func emitCPPOwnedArray(e Expression, args []string) string {
	if ownedArrayFind(e.Op) {
		return emitCPPOwnedArrayFind(e, args)
	}
	if ownedArrayFold(e.Op) {
		return emitCPPOwnedArrayFold(e, args)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { ", cppType(e.Type))
	if e.Op == "dynamic-new" {
		for i, a := range args {
			fmt.Fprintf(&out, "auto kir_box_arg%d = %s; ", i, cppOwnedArrayOperand(e.Arguments[i], a))
		}
		fmt.Fprintf(&out, "%s kir_box_out; kir_box_out.reserve(%d); ", cppType(e.Type), len(args))
		for i := range args {
			fmt.Fprintf(&out, "kir_box_out.push_back(std::move(kir_box_arg%d)); ", i)
		}
		out.WriteString("return kir_box_out; }())")
		return out.String()
	}
	for i, a := range args {
		mode := ownedArrayArgumentMode(e, i)
		binding := "auto"
		if (i == 0 || ownedArrayComparison(e.Op) && i == 1) && mode == OwnershipBorrow {
			binding = "const auto&"
		}
		if (i == 0 || ownedArrayTransfer(e.Op) && i == 1) && mode == OwnershipBorrowMut {
			binding = "auto&&"
		}
		if mode == OwnershipConsume {
			a = cppOwnedArrayOperand(e.Arguments[i], a)
		}
		fmt.Fprintf(&out, "%s kir_box_arg%d = %s; ", binding, i, a)
	}
	if ownedArrayClone(e.Op) {
		return emitCPPOwnedArrayClone(e, out.String())
	}
	if ownedArraySplice(e.Op) {
		return emitCPPOwnedArraySplice(e, out.String())
	}
	if ownedArrayRangeMutation(e.Op) {
		return emitCPPOwnedArrayRangeMutation(e, out.String())
	}
	if ownedArrayComparison(e.Op) {
		return emitCPPOwnedArrayComparison(e, out.String())
	}
	if ownedArrayValueAccess(e.Op) {
		return emitCPPOwnedArrayValueAccess(e, out.String())
	}
	if ownedArrayCallback(e.Op) {
		return emitCPPOwnedArrayCallback(e, out.String())
	}
	switch e.Op {
	case "dynamic-len":
		out.WriteString("return static_cast<std::int64_t>(kir_box_arg0.size()); ")
	case "dynamic-append":
		for i := 1; i < len(args); i++ {
			fmt.Fprintf(&out, "kir_box_arg0.push_back(std::move(kir_box_arg%d)); ", i)
		}
		out.WriteString("return kir_box_arg0; ")
	case "dynamic-concat":
		fmt.Fprintf(&out, "%s kir_box_out; ", cppType(e.Type))
		for i := range args {
			fmt.Fprintf(&out, "for (auto& kir_box_item : kir_box_arg%d) kir_box_out.push_back(std::move(kir_box_item)); ", i)
		}
		out.WriteString("return kir_box_out; ")
	case "dynamic-reversed":
		out.WriteString("std::reverse(kir_box_arg0.begin(), kir_box_arg0.end()); return kir_box_arg0; ")
	case "dynamic-slice":
		start, end := "std::int64_t{0}", "std::numeric_limits<std::int64_t>::max()"
		if len(args) > 1 {
			start = "kir_box_arg1"
		}
		if len(args) > 2 {
			end = "kir_box_arg2"
		}
		fmt.Fprintf(&out, "const auto kir_box_first = kir_dynamic_offset(kir_box_arg0.size(), %s); const auto kir_box_last = kir_dynamic_offset(kir_box_arg0.size(), %s); %s kir_box_out; if (kir_box_first < kir_box_last) { kir_box_out.reserve(kir_box_last - kir_box_first); for (auto i=kir_box_first; i<kir_box_last; ++i) kir_box_out.push_back(std::move(kir_box_arg0.at(i))); } return kir_box_out; ", start, end, cppType(e.Type))
	case "dynamic-box-reserve", "dynamic-box-capacity":
		return emitCPPOwnedArrayStorage(e, out.String())
	case "dynamic-box-push", "dynamic-box-insert":
		return emitCPPOwnedArrayInsert(e, out.String())
	case "dynamic-box-transfer-range", "dynamic-box-transfer", "dynamic-box-transfer-all", "dynamic-box-exchange":
		return emitCPPOwnedArrayTransfer(e, out.String())
	case "dynamic-box-swap", "dynamic-box-move", "dynamic-box-clear", "dynamic-box-truncate":
		return emitCPPOwnedArrayLayout(e, out.String())
	case "dynamic-box-pop", "dynamic-box-shift", "dynamic-box-remove":
		return emitCPPOwnedArrayExtraction(e, out.String())
	case "dynamic-box-read":
		fmt.Fprintf(&out, "%s kir_box_out{}; kir_box_out.F0 = kir_dynamic_in_range(kir_box_arg0, kir_box_arg1); if (kir_box_out.F0) kir_box_out.F1 = kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg1)).read(); return kir_box_out; ", cppType(e.Type))
	case "dynamic-box-write", "dynamic-box-replace":
		out.WriteString("const bool kir_box_ok = kir_dynamic_in_range(kir_box_arg0, kir_box_arg1); if (kir_box_ok) ")
		if e.Op == "dynamic-box-write" {
			out.WriteString("kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg1)).write(std::move(kir_box_arg2)); ")
		} else {
			out.WriteString("kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg1)) = std::move(kir_box_arg2); ")
		}
		out.WriteString("return kir_box_ok; ")
	}
	out.WriteString("}())")
	return out.String()
}
