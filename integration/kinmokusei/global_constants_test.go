package kirbridge

import "testing"

func TestSourceBridgeGlobalConstantDifferential(t *testing.T) {
	checkNativeDifferential(t, "global_constants/main.km", "global_constants_oracle.go", "int64", controlBoundaryValues(9826), 24)
}
func TestSourceBridgeGlobalConstantFailures(t *testing.T) {
	checkSourceFailures(t, "global_constants/main.km", "global_constants_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "index out of range"})
}
