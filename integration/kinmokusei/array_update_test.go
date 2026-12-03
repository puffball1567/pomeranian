package kirbridge

import "testing"

func TestSourceBridgeArrayUpdateDifferential(t *testing.T) {
	checkNativeDifferential(t, "array_updates.km", "array_updates_oracle.go", "int64", controlBoundaryValues(9814), 112)
}

func TestSourceBridgeArrayUpdateFailures(t *testing.T) {
	checkSourceFailures(t, "array_updates.km", "array_updates_oracle.go", []string{
		"index out of range", "index out of range", "integer divide by zero", "negative shift amount", "integer divide by zero",
	})
}

func TestBridgeArrayUpdateBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64 {let a:[2]int8=[1,2];a[0]+=128;return 0;}`,
		`function result():int64 {let a:[2]uint8=[1,2];a[0]-= -1;return 0;}`,
		`function result():int64 {let a:[2]int64=[1,2];a[2]++;return 0;}`,
		`function result():int64 {let a:[2]int64=[1,2];a[-1]--;return 0;}`,
		`function result():int64 {let a:[2]boolean=[true,false];a[0]++;return 0;}`,
		`function result():int64 {let a:[2]int64=[1,2];a[0]<<= -1;return 0;}`,
		`function result():int64 {let a:[2]int64=[1,2];a[0]/=0;return 0;}`,
		`function result():int64 {let a:[2]int64=[1,2];a[0]%=0;return 0;}`,
		`function result():int64 {let a:[2]int8=[1,2];a[0]+=uint8(1);return 0;}`,
		`function make():[2]int64 {return [1,2];}function result():int64 {make()[0]++;return 0;}`,
		`function result():int64 {let a:int64[]=[1,2];a[0]++;return 0;}`,
	} {
		rejectControlSource(t, source)
	}
}
