package kirbridge

import "testing"

func TestSourceBridgeFunctionNilDifferential(t *testing.T) {
	checkNativeDifferential(t, "function_nil.km", "function_nil_oracle.go", "int64", controlBoundaryValues(9821), 20)
}
func TestBridgeFunctionNilRelocation(t *testing.T) { checkRelocatedIdentity(t, "function_nil.km") }
func TestSourceBridgeFunctionNilFailures(t *testing.T) {
	checkSourceFailures(t, "function_nil.km", "function_nil_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "index out of range"})
}
func TestBridgeFunctionNilBoundaries(t *testing.T) {
	for _, code := range []string{
		`alias F=(x:int64)=>int64;function result():int64{let f:F|null=null;return f(1);}`,
		`alias F=(x:int64)=>int64;function run(f:F|null):int64{if(f===null){return f(1);}return 0;}function result():int64{return run(null);}`,
		`alias F=(x:int64)=>int64;function id(x:int64):int64{return x;}function result():int64{let f:F|null=id;f=null;return f(1);}`,
		`function result():int64{let x:int64|null=null;return 0;}`,
		`function result():int64{const a:[1]int64=[null];return a[0];}`,
		`function result():int64{const p:{x:int64}={x:null};return p.x;}`,
		`alias F=(x:int64)=>int64;function result():int64{let f:F|null=null;if(f<null){return 1;}return 0;}`,
		`alias F=(x:int64)=>int64;function result():int64{let a:F|null=null;let b:F|null=null;if(a==b){return 1;}return 0;}`,
	} {
		rejectControlSource(t, code)
	}
}
