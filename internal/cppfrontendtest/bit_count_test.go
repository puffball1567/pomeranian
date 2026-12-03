package cppfrontendtest

import (
	"math/bits"
	"strings"
	"testing"
)

const bitCountSource = `function Input(x:int64):uint64{return uint64(x);}
function Evaluate(x:int64):int64{
 const a=uint8(x);const b=uint16(x);const c=uint32(x);const d=Input(x);
 const table=[popcount(a),countLeadingZeros(a),countTrailingZeros(a)];
 const record={p:popcount(b),l:countLeadingZeros(b),r:countTrailingZeros(b)};
 const cb=(v:uint32):int64=>popcount(v)+countLeadingZeros(v)+countTrailingZeros(v);
 popcount(d);
 return table[0]+table[1]+table[2]+record.p+record.l+record.r+cb(c)+popcount(d)+countLeadingZeros(d)+countTrailingZeros(d);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendBitCountDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, bitCountSource, func(x int64) int64 {
		a, b, c, d := uint8(x), uint16(x), uint32(x), uint64(x)
		return int64(bits.OnesCount8(a) + bits.LeadingZeros8(a) + bits.TrailingZeros8(a) + bits.OnesCount16(b) + bits.LeadingZeros16(b) + bits.TrailingZeros16(b) + bits.OnesCount32(c) + bits.LeadingZeros32(c) + bits.TrailingZeros32(c) + bits.OnesCount64(d) + bits.LeadingZeros64(d) + bits.TrailingZeros64(d))
	})
}

func TestCPPFrontendBitCountRejections(t *testing.T) {
	for _, expr := range []string{`popcount(1)`, `popcount(true)`, `popcount()`, `popcount(uint8(1),uint8(2))`, `countLeadingZeros([1])`, `countTrailingZeros({x:1})`, `popcount(int64(-1))`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{return `+expr+`;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid bit count: %s", expr)
		}
	}
}

func TestCPPFrontendBitCountSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Value():uint8{return 7;}function result():int64{return popcount(Value());}`)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	if strings.Count(string(out), `"op":"call"`) != 1 {
		t.Fatal("argument duplicated")
	}
}

func TestCPPFrontendBitCountShadowing(t *testing.T) {
	checkScalarLoopDifferential(t, `function popcount(x:int64):int64{return x+1;}function Evaluate(x:int64):int64{const countLeadingZeros=(v:int64):int64=>v+2;return popcount(x)+countLeadingZeros(x);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 1 + x + 2 })
}

func TestCPPFrontendBitCountTrap(t *testing.T) {
	checkCPPFrontendTrap(t, `function result():int64{return popcount(uint64(1/0));}`)
}
