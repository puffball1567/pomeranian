package kirbridge

import "testing"

func TestSourceBridgeRangeDifferential(t *testing.T) {
	checkNativeDifferential(t, "range.km", "range_oracle.go", "int64", controlBoundaryValues(9812), 20)
}

func TestBridgeRangeBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64 { for(const i of 5) {} return 0; }`,
		`function result():int64 { for(const _ of 5) {} return 0; }`,
		`function result():int64 { for(const i of true) {} return 0; }`,
		`function result():int64 { for(const [i,j] of uint8(5)) {} return 0; }`,
		`function result():int64 { for(const i:uint16 of uint8(5)) {} return 0; }`,
		`function result():int64 { for(const i of uint8(5)) { i=1; } return 0; }`,
		`function result():int64 { for(const i of uint8(5)) {} return int64(i); }`,
		`function result():int64 { for(const i of uint8(5)) { break; i++; } return 0; }`,
		`function result():int64 { for(const i of uint8(5)) { return 1; } }`,
		`function result():int64 { for(const i of [1,2]) {} return 0; }`,
	} {
		rejectControlSource(t, source)
	}
}
