package kirbridge

import "testing"

func TestSourceBridgeCallbackStorageDifferential(t *testing.T) {
	checkNativeDifferential(t, "callback_storage.km", "callback_storage_oracle.go", "int64", controlBoundaryValues(9820), 24)
}
func TestBridgeCallbackStorageRelocation(t *testing.T) {
	checkRelocatedIdentity(t, "callback_storage.km")
}
func TestSourceBridgeCallbackStorageFailures(t *testing.T) {
	checkSourceFailures(t, "callback_storage.km", "callback_storage_oracle.go", []string{"index out of range", "integer divide by zero", "negative shift amount", "index out of range"})
}
func TestBridgeCallbackStorageBoundaries(t *testing.T) {
	for _, code := range []string{
		`function id(x:int64):int64{return x;}function result():int64{const p={f:id};if(p==p){return 1;}return 0;}`,
		`function id(x:int64):int64{return x;}function result():int64{const a:[1](x:int64)=>int64=[id];if(a==a){return 1;}return 0;}`,
		`function result():int64{let p:{f:(x:int64)=>int64};return p.f(1);}`,
		`function result():int64{let p:[1](x:int64)=>int64;return p[0](1);}`,
		`function result():int64{const p:{f:(x:int64)=>int64}={};return p.f(1);}`,
		`function result():int64{let x:int64=1;const p={f:():int64=>x};return p.f();}`,
		`function id(x:int64):int64{return x;}function result():int64{let p={f:id};p.f++;return 0;}`,
		`function id(x:int64):int64{return x;}function result():int64{const p:[1](x:int64)=>int64=[id];return p[1](1);}`,
	} {
		rejectControlSource(t, code)
	}
}
