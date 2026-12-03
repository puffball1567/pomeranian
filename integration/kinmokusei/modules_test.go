package kirbridge

import "testing"

func TestSourceBridgeModuleDifferential(t *testing.T) {
	checkNativeDifferential(t, "modules/main.km", "modules_oracle.go", "int64", controlBoundaryValues(9825), 16)
}
func TestSourceBridgeModuleFailures(t *testing.T) {
	checkSourceFailures(t, "modules/main.km", "modules_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "index out of range"})
}
