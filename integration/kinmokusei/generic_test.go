package kirbridge

import "testing"

func TestSourceBridgeGenericDifferential(t *testing.T) {
	checkNativeDifferential(t, "generic_functions.km", "generic_functions_oracle.go", "int64", controlBoundaryValues(9822), 40)
}
func TestBridgeGenericRelocation(t *testing.T) { checkRelocatedIdentity(t, "generic_functions.km") }
func TestSourceBridgeGenericFailures(t *testing.T) {
	checkSourceFailures(t, "generic_functions.km", "generic_functions_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "index out of range"})
}
