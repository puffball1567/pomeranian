package kirbridge

import "testing"

func TestSourceBridgeGenericAliasDifferential(t *testing.T) {
	checkNativeDifferential(t, "generic_aliases.km", "generic_aliases_oracle.go", "int64", controlBoundaryValues(9823), 32)
}
func TestBridgeGenericAliasRelocation(t *testing.T) { checkRelocatedIdentity(t, "generic_aliases.km") }
func TestSourceBridgeGenericAliasFailures(t *testing.T) {
	checkSourceFailures(t, "generic_aliases.km", "generic_aliases_oracle.go", []string{"index out of range", "integer divide by zero", "negative shift amount", "index out of range"})
}
