package kir

// String parameter modes are explicit: default native value passing remains
// limited to the scalar/fixed-array boundary.
func foreignStringParameterMode(mode string) bool {
	return mode == "string-view" || mode == "string-const-ref" || mode == "string-value" || mode == "c-string" || mode == "string-buffer" || mode == "string-rvalue-ref" || mode == "string-const-rvalue-ref" || mode == "string-view-const-ref" || mode == "string-view-rvalue-ref" || mode == "string-view-const-rvalue-ref"
}
