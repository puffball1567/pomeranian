package kirbridge

import "testing"

func TestSourceBridgeArrowDifferential(t *testing.T) {
	checkNativeDifferential(t, "arrows.km", "arrows_oracle.go", "int64", controlBoundaryValues(9816), 12)
}
func TestBridgeArrowBoundaries(t *testing.T) {
	for _, source := range []string{
		`let Arrow=(v:int64):int64=>v;function result():int64{return Arrow(1);}`,
		`function result():int64{let x:int64=7;const Arrow=():int64=>x;x=9;return Arrow();}`,
		`function result():int64{let x:int64=7;const Arrow=():int64=>{x++;return x;};return Arrow();}`,
		`const Arrow=(v:int64):int64=>v;const Alias=Arrow;function result():int64{return Alias(1);}`,
		`const result=():void=>{};`,
	} {
		rejectControlSource(t, source)
	}
}
func TestBridgeArrowRelocation(t *testing.T) { checkRelocatedIdentity(t, "arrows.km") }
