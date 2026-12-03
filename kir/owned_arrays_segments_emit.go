package kir

import "fmt"

func emitCPPOwnedArraySegment(e Expression, prefix string) string {
	code := prefix + `const auto kir_segment_size = kir_box_arg0.size();
const auto kir_segment_first = kir_dynamic_offset(kir_segment_size, kir_box_arg1);
using kir_segment_difference = typename std::remove_reference_t<decltype(kir_box_arg0)>::difference_type;
`
	if e.Op == "dynamic-box-rotate-at" {
		return code + `if (kir_segment_first != 0 && kir_segment_first != kir_segment_size)
 std::rotate(kir_box_arg0.begin(), kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_first), kir_box_arg0.end());
return static_cast<std::int64_t>(kir_segment_size); }())`
	}
	end := "kir_segment_size"
	if len(e.Arguments) == 3 {
		end = "kir_dynamic_offset(kir_segment_size, kir_box_arg2)"
	}
	code += fmt.Sprintf("const auto kir_segment_last = %s; ", end)
	if e.Op == "dynamic-box-extract-range" {
		code += fmt.Sprintf(`%s kir_segment_out;
if (kir_segment_first >= kir_segment_last) return kir_segment_out;
kir_segment_out.reserve(kir_segment_last - kir_segment_first);
for (std::size_t kir_segment_index = kir_segment_first; kir_segment_index < kir_segment_last; ++kir_segment_index)
 kir_segment_out.push_back(std::move(kir_box_arg0.at(kir_segment_index)));
`, cppType(e.Type))
	} else {
		code += "if (kir_segment_first >= kir_segment_last) return std::int64_t{0}; "
	}
	code += `kir_box_arg0.erase(kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_first),
 kir_box_arg0.begin() + static_cast<kir_segment_difference>(kir_segment_last));
`
	if e.Op == "dynamic-box-extract-range" {
		return code + "return kir_segment_out; }())"
	}
	return code + "return static_cast<std::int64_t>(kir_segment_last - kir_segment_first); }())"
}
