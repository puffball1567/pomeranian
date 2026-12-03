package kirbridge

import "testing"

func TestSourceBridgeMethodDifferential(t *testing.T) {
	checkNativeDifferential(t, "methods/main.km", "methods_oracle.go", "int64", controlBoundaryValues(9828), 32)
}
func TestSourceBridgeMethodFailures(t *testing.T) {
	checkSourceFailures(t, "methods/main.km", "methods_oracle.go", []string{"integer divide by zero", "negative shift amount", "integer divide by zero", "integer divide by zero", "index out of range", "index out of range", "negative shift amount", "negative shift amount"})
}
