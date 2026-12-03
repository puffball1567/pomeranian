package kirbridge

import "testing"

func TestSourceBridgeArrayDifferential(t *testing.T) {
	checkNativeDifferential(t, "arrays.km", "arrays_oracle.go", "int64", controlBoundaryValues(9813), 22)
}

func TestBridgeArrayBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64 { let a:[2]int64=[1,2]; return a[-1]; }`,
		`function result():int64 { let a:[2]int64=[1,2]; return a[2]; }`,
		`function result():int64 { let a:[2]int64=[1,2]; return a[true]; }`,
		`function result():int64 { let a:[2]boolean=[true,false]; a[0]+=1; return 0; }`,
		`function result():int64 { let a:[2]int64=[1,2]; a[0]=true; return a[0]; }`,
		`function result():int64 { let a:[2]int8=[128,0]; return int64(a[0]); }`,
		`function result():int64 { let a:[]int64=[1,2]; return a[0]; }`,
		`function result():int64 { let a:[2]int64=[1,2]; for(const [i,v] of a) {} return 0; }`,
		`function result():[2]int64 { return [1,2]; }`,
		`function result():int64 { let a:[2]int64=[1,2]; let b:[2]int64=[1,2]; if(a<b) {return 1;} return 0; }`,
	} {
		rejectControlSource(t, source)
	}
}

func TestSourceBridgeArrayFailures(t *testing.T) {
	checkSourceFailures(t, "arrays.km", "arrays_oracle.go", []string{
		"index out of range", "index out of range", "integer divide by zero", "integer divide by zero",
	})
}
