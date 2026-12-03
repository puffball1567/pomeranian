package kirbridge

import "testing"

func TestSourceBridgeEnumDifferential(t *testing.T) {
	checkNativeDifferential(t, "enums/main.km", "enums_oracle.go", "int64", controlBoundaryValues(9827), 32)
}

func TestSourceBridgeEnumFailures(t *testing.T) {
	checkSourceFailures(t, "enums/main.km", "enums_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "index out of range"})
}
