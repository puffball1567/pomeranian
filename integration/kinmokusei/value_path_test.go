package kirbridge

import "testing"

func TestSourceBridgeValuePathDifferential(t *testing.T) {
	checkNativeDifferential(t, "value_paths.km", "value_paths_oracle.go", "int64", controlBoundaryValues(9818), 116)
}
func TestBridgeValuePathRelocation(t *testing.T) { checkRelocatedIdentity(t, "value_paths.km") }
func TestSourceBridgeValuePathFailures(t *testing.T) {
	checkSourceFailures(t, "value_paths.km", "value_paths_oracle.go", []string{"integer divide by zero", "index out of range", "index out of range", "integer divide by zero", "negative shift amount", "index out of range", "negative shift amount", "integer divide by zero"})
}
func TestBridgeValuePathBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64{let a:[1]{x:int64}=[{x:1}];a[1].x++;return 0;}`,
		`function result():int64{let a:{x:[1]int64}={x:[1]};a.x[-1]=0;return 0;}`,
		`function result():int64{let a:[1]{x:boolean}=[{x:true}];a[0].x++;return 0;}`,
		`function result():int64{let a:[1]{x:int64}=[{x:1}];a[0].missing=2;return 0;}`,
		`function result():int64{let a:[1]{x:int8}=[{x:1}];a[0].x=128;return 0;}`,
		`function result():int64{let a:[1]{x:int8}=[{x:1}];a[0].x<<=-1;return 0;}`,
		`function make():[1]{x:int64}{return [{x:1}];}function result():int64{make()[0].x=3;return 0;}`,
	} {
		rejectControlSource(t, source)
	}
}
