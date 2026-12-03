package kirbridge

import "testing"

func TestSourceBridgeNestedArrayDifferential(t *testing.T) {
	checkNativeDifferential(t, "nested_arrays.km", "nested_arrays_oracle.go", "int64", controlBoundaryValues(9815), 116)
}
func TestBridgeNestedArrayBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];return a[0][2];}`,
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];return a[2][0];}`,
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];a[0][2]=7;return 0;}`,
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];a[2][0]++;return 0;}`,
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];a[0]=[1,2,3];return 0;}`,
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];a[0][0][0]=7;return 0;}`,
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];a[0][0]+=true;return 0;}`,
		`function result():int64 {let a:[2][2]boolean=[[true,false],[false,true]];a[0][0]++;return 0;}`,
		`function result():int64 {let a:[2][2]int64=[[1,2],[3,4]];for(const [i,row] of a){}return 0;}`,
	} {
		rejectControlSource(t, source)
	}
}

func TestSourceBridgeNestedArrayFailures(t *testing.T) {
	checkSourceFailures(t, "nested_arrays.km", "nested_arrays_oracle.go", []string{
		"index out of range", "index out of range", "index out of range", "integer divide by zero", "negative shift amount", "index out of range",
	})
}
