package kir

import "fmt"

// Native strings are owning source values with explicit native ABI modes.
// Fixed owning-string arrays use the separate bounded snapshot profile.
func nativeStringResultMode(mode string) bool {
	return mode == "string-value" || NativeStringViewResultMode(mode)
}

func validateNativeStringResult(f Function) error {
	c := f.ForeignCPP
	if !nativeStringResultMode(c.ResultPassing) {
		if f.Result == TypeString {
			p, ok := NativeReferenceResultProjection(c.ResultPassing)
			if !ok || p.Discard {
				return fmt.Errorf("native string results require an explicit value or copy mode")
			}
		}
		return nil
	}
	if f.Result != TypeString || (!nativeMethodOperation(c.ObjectOperation) && c.ObjectOperation != "function") {
		return fmt.Errorf("native string result modes require a string method or owner-argument function")
	}
	life := ""
	if NativeStringViewResultMode(c.ResultPassing) {
		life = "until-copy"
	}
	if c.ResultLifetime != life {
		return fmt.Errorf("native string result lifetime does not match its mode")
	}
	return nil
}

func cppNativeStringArgument(mode, arg string) (nativeArgumentEmission, bool) {
	switch mode {
	case "string-value":
		return nativeArgumentEmission{"std::string", "std::move(" + arg + ")", "std::string&&"}, true
	case "string-const-ref":
		return nativeArgumentEmission{"const std::string&", "static_cast<const std::string&>(" + arg + ")", "const std::string&"}, true
	case "string-rvalue-ref":
		return nativeArgumentEmission{"std::string&&", "std::move(" + arg + ")", "std::string&&"}, true
	case "string-const-rvalue-ref":
		return nativeArgumentEmission{"const std::string&&", "static_cast<const std::string&&>(std::move(" + arg + "))", "const std::string&&"}, true
	case "string-view":
		typ, expr := cppForeignStringView(arg)
		return nativeArgumentEmission{typ, expr, typ}, true
	case "string-view-const-ref":
		typ, expr := cppForeignStringView(arg)
		ref := "const " + typ + "&"
		return nativeArgumentEmission{ref, "static_cast<" + ref + ">(" + expr + ")", ref}, true
	case "string-view-rvalue-ref":
		typ, expr := cppForeignStringView(arg)
		return nativeArgumentEmission{typ + "&&", expr, typ + "&&"}, true
	case "string-view-const-rvalue-ref":
		typ, expr := cppForeignStringView(arg)
		ref := "const " + typ + "&&"
		return nativeArgumentEmission{ref, "static_cast<" + ref + ">(" + expr + ")", ref}, true
	}
	return nativeArgumentEmission{}, false
}

func cppNativeStringResult(f Function, call string) (string, string, bool) {
	if f.Result != TypeString {
		return "", "", false
	}
	if NativeStringViewResultMode(f.ForeignCPP.ResultPassing) {
		typ, body := cppForeignResult(f, call)
		return typ, body, true
	}
	if _, ok := NativeReferenceResultProjection(f.ForeignCPP.ResultPassing); ok {
		// Force a copy even from T&&: moving could change a still-borrowed owner or
		// observable native destruction state despite a copy-result contract.
		return cppNativeReferenceResult(f, "std::string"), "  const std::string& native_string = " + call + ";\n  return std::string(native_string);\n", true
	}
	return "std::string", "  return " + call + ";\n", true
}
