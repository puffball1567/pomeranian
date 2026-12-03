package kirbridge

import "testing"

func TestSourceBridgeExportDifferential(t *testing.T) {
	checkNativeDifferential(t, "exports/main.km", "exports_oracle.go", "int64", controlBoundaryValues(9829), 32)
}
func TestSourceBridgeExportFailures(t *testing.T) {
	checkSourceFailures(t, "exports/main.km", "exports_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "index out of range", "negative shift amount", "integer divide by zero"})
}
