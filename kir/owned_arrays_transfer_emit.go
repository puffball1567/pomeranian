package kir

import "strings"

func emitCPPOwnedArrayTransfer(e Expression, prefix string) string {
	var out strings.Builder
	out.WriteString(prefix)
	if e.Op != "dynamic-box-exchange" {
		out.WriteString("if (std::addressof(kir_box_arg0) == std::addressof(kir_box_arg1)) return false; ")
	}
	if e.Op == "dynamic-box-transfer-range" {
		return emitCPPOwnedArrayRange(out.String())
	}
	switch e.Op {
	case "dynamic-box-exchange":
		out.WriteString("if (!kir_dynamic_in_range(kir_box_arg0, kir_box_arg2) || !kir_dynamic_in_range(kir_box_arg1, kir_box_arg3)) return false; std::swap(kir_box_arg0.at(static_cast<std::size_t>(kir_box_arg2)), kir_box_arg1.at(static_cast<std::size_t>(kir_box_arg3))); ")
	case "dynamic-box-transfer":
		out.WriteString("if (!kir_dynamic_in_range(kir_box_arg1, kir_box_arg2) || kir_box_arg0.size() == kir_box_arg0.max_size()) return false; const auto kir_box_index = static_cast<std::size_t>(kir_box_arg2); kir_box_arg0.push_back(std::move(kir_box_arg1.at(kir_box_index))); using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg1)>::difference_type; kir_box_arg1.erase(kir_box_arg1.begin() + static_cast<kir_box_difference>(kir_box_index)); ")
	case "dynamic-box-transfer-all":
		out.WriteString("if (kir_box_arg1.size() > kir_box_arg0.max_size() - kir_box_arg0.size()) return false; kir_box_arg0.reserve(kir_box_arg0.size() + kir_box_arg1.size()); for (auto& kir_box_item : kir_box_arg1) kir_box_arg0.push_back(std::move(kir_box_item)); kir_box_arg1.clear(); ")
	}
	out.WriteString("return true; }())")
	return out.String()
}
