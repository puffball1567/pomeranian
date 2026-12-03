package kirbridge

import "testing"

func TestSourceBridgeMinMaxDifferential(t *testing.T) {
	checkNativeDifferential(t, "minmax.km", "minmax_oracle.go", "int64", controlBoundaryValues(9824), 40)
}
func TestBridgeMinMaxRelocation(t *testing.T) { checkRelocatedIdentity(t, "minmax.km") }
func TestSourceBridgeMinMaxArrayFailures(t *testing.T) {
	checkSourceFailures(t, "minmax_array_failures.km", "minmax_array_failures_oracle.go", []string{"integer divide by zero", "integer divide by zero", "integer divide by zero"})
}
func TestSourceBridgeMinMaxFailures(t *testing.T) {
	checkSourceFailures(t, "minmax.km", "minmax_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "index out of range"})
}
