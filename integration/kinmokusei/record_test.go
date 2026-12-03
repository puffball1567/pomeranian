package kirbridge

import "testing"

func TestSourceBridgeRecordDifferential(t *testing.T) {
	checkNativeDifferential(t, "records.km", "records_oracle.go", "int64", controlBoundaryValues(9817), 24)
}

func TestBridgeRecordRelocation(t *testing.T) { checkRelocatedIdentity(t, "records.km") }

func TestSourceBridgeRecordFailures(t *testing.T) {
	checkSourceFailures(t, "records.km", "records_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "integer divide by zero"})
}

func TestBridgeRecordBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64{const p={x:int64(1)};if(p==p){return 1;}return 0;}`,
		`alias P={x:string};function result():int64{return 0;}`,
		`alias P={x:int64[]};function result():int64{return 0;}`,
		`type P=distinct [2]int64;function result():int64{return 0;}`,
		`alias P={x:int64};function result():int64{const p:P={};return p.x;}`,
		`alias P={x:int8};function result():int64{const p:P={x:128};return int64(p.x);}`,
		`function result():int64{const p={x:int64(1)};return p.missing;}`,
		`function result():int64{const p={x:int64(1)};const f=():int64=>p.x;return f();}`,
	} {
		rejectControlSource(t, source)
	}
}
