package kir

// A renamed C export has one private native implementation and one public
// wrapper. Internal calls keep their checked identity and native bool types.
func cppInternalFunction(function Function) Function {
	if function.ExportC && function.ExportSymbol != "" && function.ExportSymbol != function.Symbol {
		function.ExportC = false
		function.ExportSymbol = ""
	}
	return function
}
