package kir

import "strconv"

func foreignSpanResultMode(mode string) bool {
	return mode == "array-span-copy" || mode == "array-span-fixed-copy"
}

func cppForeignSpanResult(function Function, call string) (string, string) {
	n, element, _ := ArrayInfo(function.Result)
	count := strconv.FormatUint(n, 10)
	native := "std::span<const " + cppType(element)
	if function.ForeignCPP.ResultPassing == "array-span-fixed-copy" {
		native += ", " + count
	}
	native += ">"
	body := "  const auto kir_view = " + call + ";\n"
	if function.ForeignCPP.ResultPassing == "array-span-copy" {
		body += "  if (kir_view.size() != " + count + ") kir_trap();\n"
	}
	body += "  " + cppType(function.Result) + " kir_copy{};\n"
	body += "  for (std::size_t i = 0; i < kir_copy.size(); ++i) kir_copy[i] = kir_view[i];\n"
	return native, body + "  return kir_copy;\n"
}

func hasForeignSpanResult(module Module) bool {
	for _, f := range module.Functions {
		if f.ForeignCPP != nil && foreignSpanResultMode(f.ForeignCPP.ResultPassing) {
			return true
		}
	}
	return false
}
