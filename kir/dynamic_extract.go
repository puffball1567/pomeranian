package kir

import "fmt"

func dynamicExtractOperation(op string) bool {
	return op == "dynamic-pop" || op == "dynamic-shift" || op == "dynamic-remove"
}

func dynamicExtractResult(element Type) Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: element}, {Name: "rest", Type: DynamicArrayType(element)}})
}

func validateDynamicExtract(e Expression, element Type) error {
	count := 1
	if e.Op == "dynamic-remove" {
		count = 2
	}
	if len(e.Arguments) != count || e.Type != dynamicExtractResult(element) {
		return fmt.Errorf("array extraction requires matching {ok,value,rest} and operand count")
	}
	if count == 2 && !isRuntimeInteger(e.Arguments[1].Type) {
		return fmt.Errorf("arrayRemoveAt index requires a fixed-width integer")
	}
	return nil
}

func emitCPPDynamicExtractBody(e Expression) string {
	// The by-value stage owns the remainder before the index runs.
	restField, _, _ := RecordFieldInfo(e.Type, "rest")
	valueField, valueType, _ := RecordFieldInfo(e.Type, "value")
	okField, _, _ := RecordFieldInfo(e.Type, "ok")
	rest := fmt.Sprintf("kir_extract_out.F%d", restField)
	value := fmt.Sprintf("kir_extract_out.F%d", valueField)
	present := fmt.Sprintf("kir_extract_out.F%d", okField)
	body := cppType(e.Type) + " kir_extract_out{}; " + rest + " = std::move(kir_dynamic_arg0); "
	valid, index := "!"+rest+".empty()", "std::size_t{0}"
	if e.Op == "dynamic-remove" {
		valid, index = "kir_dynamic_in_range("+rest+", kir_dynamic_arg1)", "static_cast<std::size_t>(kir_dynamic_arg1)"
	} else if e.Op == "dynamic-pop" {
		index = rest + ".size() - 1"
	}
	item := rest + "[kir_extract_index]"
	if cppHeapStorageValue(valueType) {
		item = "std::move(" + item + ")"
	}
	body += "if (" + valid + ") { const auto kir_extract_index = " + index + "; " + present + " = true; " + value + " = " + item + "; "
	if e.Op == "dynamic-pop" {
		body += rest + ".pop_back(); "
	} else {
		body += rest + ".erase(" + rest + ".begin() + static_cast<typename decltype(" + rest + ")::difference_type>(kir_extract_index)); "
	}
	return body + "} return kir_extract_out; "
}
