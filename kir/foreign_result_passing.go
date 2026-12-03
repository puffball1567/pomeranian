package kir

import "fmt"

// Borrowed view results require an explicit copy-lifetime promise.
func validateForeignResultPassing(function Function) error {
	if len(function.ForeignCPP.OutputPassing) != 0 && !foreignOutFieldsMode(function.ForeignCPP.ResultPassing) {
		return fmt.Errorf("outputPassing requires out-fields or out-fields-status")
	}
	if len(function.ForeignCPP.OutputFields) != 0 && !foreignOutFieldsMode(function.ForeignCPP.ResultPassing) {
		return fmt.Errorf("outputFields requires out-fields or out-fields-status")
	}
	if foreignInOutResultMode(function.ForeignCPP.ResultPassing) {
		return validateForeignInOutResult(function)
	}
	if foreignOutResultMode(function.ForeignCPP.ResultPassing) {
		return validateForeignOutResult(function)
	}
	if foreignPointerResultMode(function.ForeignCPP.ResultPassing) {
		return validateForeignPointerResult(function)
	}
	if foreignSpanResultMode(function.ForeignCPP.ResultPassing) {
		if !foreignArrayValueType(function.Result) || function.ForeignCPP.ResultLifetime != "until-copy" {
			return fmt.Errorf("span-copy results require a supported fixed array and until-copy lifetime")
		}
		return nil
	}
	if function.ForeignCPP.ResultPassing == "const-ref-copy" {
		if (!foreignReferenceCopyType(function.Result) && !NativeSnapshotType(function.Result)) || function.ForeignCPP.ResultLifetime != "until-copy" {
			return fmt.Errorf("const-ref-copy requires a supported value result and until-copy lifetime")
		}
		return nil
	}
	if foreignReferenceProjection(function.ForeignCPP.ResultPassing) {
		if (!NativeSnapshotType(function.Result) && function.Result != TypeString) || function.ForeignCPP.ResultLifetime != "until-copy" {
			return fmt.Errorf("reference copies require a bounded scalar, enum, fixed-array or string result and until-copy lifetime")
		}
		return nil
	}
	if NativeStringViewResultMode(function.ForeignCPP.ResultPassing) {
		if function.Result != TypeString || function.ForeignCPP.ResultLifetime != "until-copy" {
			return fmt.Errorf("string-view-copy requires a string result and until-copy lifetime")
		}
		return nil
	}
	if function.ForeignCPP.ResultLifetime != "" {
		return fmt.Errorf("resultLifetime requires an explicit copy-result mode")
	}
	switch function.ForeignCPP.ResultPassing {
	case "":
		if foreignValueType(function.Result) || nativeStringArrayType(function.Result) || function.Result == TypeVoid {
			return nil
		}
	case "string-value":
		if function.Result == TypeString {
			return nil
		}
		return fmt.Errorf("string-value requires a string result")
	case "array-value":
		if foreignArrayValueType(function.Result) {
			return nil
		}
		return fmt.Errorf("array-value requires a supported fixed-array result")
	default:
		return fmt.Errorf("unsupported native result passing mode")
	}
	return fmt.Errorf("requires a scalar, fixed-array value, void or explicit string-value result")
}
