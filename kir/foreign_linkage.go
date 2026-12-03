package kir

import "fmt"

// Linkage describes header declarations, not source-language import syntax or
// proof of the linked implementation's behavior. A C header is included under
// extern "C"; its implementation remains a separately compiled native input.
func validateForeignLinkage(module Module, function Function) error {
	f := function.ForeignCPP
	linkage := f.LanguageLinkage
	if linkage != "" && linkage != "cpp" && linkage != "c" {
		return fmt.Errorf("languageLinkage must be c or cpp")
	}
	for _, other := range module.Functions {
		g := other.ForeignCPP
		if g != nil && g.Header == f.Header && (g.LanguageLinkage == "c") != (linkage == "c") {
			return fmt.Errorf("conflicting language linkage for header %s", f.Header)
		}
	}
	if linkage != "c" {
		return nil
	}
	if !isCIdentifier(f.Symbol) || len(f.TemplateArguments) != 0 || len(f.TemplateSpecialization) != 0 {
		return fmt.Errorf("C linkage requires an unqualified symbol without template arguments")
	}
	if foreignInOutResultMode(f.ResultPassing) {
		if err := validateForeignInOutResult(function); err != nil {
			return err
		}
	} else if foreignOutResultMode(f.ResultPassing) {
		if err := validateForeignOutResult(function); err != nil {
			return err
		}
	} else if foreignPointerResultMode(f.ResultPassing) {
		if err := validateForeignPointerResult(function); err != nil {
			return err
		}
	} else if (function.Result != TypeVoid && !isRuntimeInteger(function.Result)) || f.ResultPassing != "" || f.ResultLifetime != "" {
		return fmt.Errorf("C linkage requires a fixed-width integer or void result without result passing modes")
	}
	if len(f.ParameterPassing) != 0 && len(f.ParameterPassing) != len(function.Parameters) {
		return fmt.Errorf("C linkage parameter modes must match the parameter count")
	}
	for i, p := range function.Parameters {
		mode := "value"
		if len(f.ParameterPassing) != 0 {
			mode = f.ParameterPassing[i]
		}
		valid := false
		switch mode {
		case "value":
			resultMode := foreignInOutBaseMode(f.ResultPassing)
			valid = isRuntimeInteger(p.Type) || i == 0 && (resultMode == "inout-buffer" || resultMode == "inout-buffer-uncounted")
		case "string-buffer", "c-string":
			valid = p.Type == TypeString
		case "const-buffer":
			_, element, array := ArrayInfo(p.Type)
			valid = array && isRuntimeInteger(element)
		case "value-const-pointer", "optional-value-const-pointer", "array-const-pointer", "optional-array-const-pointer", "optional-array-const-buffer":
			valid = foreignPointerParameterType(p.Type, mode)
		}
		if !valid {
			return fmt.Errorf("unsupported C linkage parameter type/mode %s/%s", p.Type, mode)
		}
	}
	return nil
}
