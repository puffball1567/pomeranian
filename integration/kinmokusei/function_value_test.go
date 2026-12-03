package kirbridge

import "testing"

func TestSourceBridgeFunctionValueDifferential(t *testing.T) {
	checkNativeDifferential(t, "function_values.km", "function_values_oracle.go", "int64", controlBoundaryValues(9819), 24)
}
func TestBridgeFunctionValueRelocation(t *testing.T) { checkRelocatedIdentity(t, "function_values.km") }
func TestBridgeFunctionValueBoundaries(t *testing.T) {
	for _, code := range []string{
		`function result():int64{let x:int64=2;return ((v:int64):int64=>v+x)(1);}`,
		`function result():int64{let x:int64=2;let f=():int64=>{x++;return x;};return f();}`,
		`function result():int64{let f:(x:int64)=>int64;return f(1);}`,
		`function id(x:int64):int64{return x;}function result():int64{if(id==id){return 1;}return 0;}`,
		`function id(x:int64):int64{return x;}function result():int64{const f:(x:boolean)=>int64=id;return f(true);}`,
		`function make(x:int64):()=>int64{return ():int64=>x;}function result():int64{return make(1)();}`,
	} {
		rejectControlSource(t, code)
	}
}
func TestSourceBridgeFunctionValueFailures(t *testing.T) {
	checkSourceFailures(t, "function_values.km", "function_values_oracle.go", []string{"integer divide by zero", "negative shift amount", "index out of range", "integer divide by zero"})
}
