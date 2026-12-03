package kir

func cppForeignResult(function Function, call string) (string, string) {
	if foreignInOutResultMode(function.ForeignCPP.ResultPassing) {
		return cppForeignInOutResult(function, call)
	}
	if foreignPointerResultMode(function.ForeignCPP.ResultPassing) {
		if function.CPPReturnsInto != "" {
			return cppReturnsIntoResult(function, call)
		}
		return cppForeignPointerResult(function, call)
	}
	if foreignOutResultMode(function.ForeignCPP.ResultPassing) {
		return cppForeignOutResult(function, call)
	}
	if foreignSpanResultMode(function.ForeignCPP.ResultPassing) {
		return cppForeignSpanResult(function, call)
	}
	if function.ForeignCPP.ResultPassing == "const-ref-copy" {
		return cppForeignReferenceResult(function.Result, call)
	}
	if foreignReferenceProjection(function.ForeignCPP.ResultPassing) {
		return cppForeignProjectedReference(function, call)
	}
	if NativeStringViewResultMode(function.ForeignCPP.ResultPassing) {
		return cppNativeStringViewResult(function.ForeignCPP.ResultPassing, call)
	}
	return cppType(function.Result), "  return " + call + ";\n"
}

func hasForeignViewResult(module Module) bool {
	for _, function := range module.Functions {
		if function.ForeignCPP != nil && NativeStringViewResultMode(function.ForeignCPP.ResultPassing) {
			return true
		}
	}
	return false
}
