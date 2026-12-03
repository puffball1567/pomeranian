package kir

import "fmt"

// Cloning is explicit: the source is borrowed, and every destination owner is new.
func emitCPPOwnedArrayClone(e Expression, prefix string) string {
	start, end := "std::size_t{0}", "kir_box_arg0.size()"
	if e.Op == "dynamic-box-clone-range" {
		start = "kir_dynamic_offset(kir_box_arg0.size(), kir_box_arg1)"
		if len(e.Arguments) == 3 {
			end = "kir_dynamic_offset(kir_box_arg0.size(), kir_box_arg2)"
		}
	}
	code := prefix + fmt.Sprintf("const auto kir_clone_first = %s; const auto kir_clone_last = %s; %s kir_clone_out; if (kir_clone_first < kir_clone_last) { kir_clone_out.reserve(kir_clone_last - kir_clone_first); for (std::size_t kir_clone_index = kir_clone_first; kir_clone_index < kir_clone_last; ++kir_clone_index) { ", start, end, cppType(e.Type))
	value := "kir_box_arg0.at(kir_clone_index).read()"
	if e.Op != "dynamic-box-to-values" {
		payload, _ := ownedArrayPayload(e.Arguments[0].Type)
		value = cppType(OwnedScalarType(payload)) + "(" + value + ")"
	}
	return code + "kir_clone_out.push_back(" + value + "); } } return kir_clone_out; }())"
}
