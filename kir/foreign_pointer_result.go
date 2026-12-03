package kir

func foreignPointerResultMayTrap(function Function) bool {
	if function.ForeignCPP == nil || !foreignPointerResultMode(function.ForeignCPP.ResultPassing) {
		return false
	}
	shape, _ := foreignPointerMode(function.ForeignCPP.ResultPassing)
	if shape.optional {
		return false
	}
	if !shape.array {
		return true
	}
	n, _, _ := ArrayInfo(function.Result)
	return n != 0
}

func cppForeignPointerResult(function Function, call string) (string, string) {
	shape, _ := foreignPointerMode(function.ForeignCPP.ResultPassing)
	value, _ := foreignPointerValue(function)
	n, element := uint64(1), value
	if shape.array {
		n, element, _ = ArrayInfo(value)
	}
	native := cppType(element) + "*"
	if shape.constant {
		native = "const " + native
	}
	body := "  const auto kir_pointer = " + call + ";\n"
	if foreignPointerResultMayTrap(function) {
		body += "  if (kir_pointer == nullptr) kir_trap();\n"
	}
	body += "  " + cppType(function.Result) + " kir_copy{};\n"
	target := "kir_copy"
	if shape.optional {
		body += "  if (kir_pointer == nullptr) return kir_copy;\n"
		body += "  kir_copy." + recordSlot(0) + " = true;\n"
		target += "." + recordSlot(1)
	}
	if !shape.array {
		body += "  " + target + " = *kir_pointer;\n"
	} else if n != 0 {
		body += "  for (std::size_t i = 0; i < " + target + ".size(); ++i) " + target + "[i] = kir_pointer[i];\n"
	} else {
		body += "  (void)kir_pointer;\n"
	}
	return native, body + "  return kir_copy;\n"
}

func hasForeignPointerResult(module Module) bool {
	for _, f := range module.Functions {
		if f.ForeignCPP != nil && foreignPointerResultMode(f.ForeignCPP.ResultPassing) {
			return true
		}
	}
	return false
}
