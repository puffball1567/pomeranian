package cppfrontendtest

import (
	"testing"
	"unsafe"
)

const layoutQueriesSource = `type Row=[3]int64;type Packet={count:int64,ready:boolean};
function Evaluate(x:int64):int64{
 const sizes=[sizeOf<uint8>(),sizeOf<int16>(),sizeOf<int32>(),sizeOf<int64>(),sizeOf<boolean>()];
 const recordSize=sizeOf<Packet>();const alignment=alignOf<Packet>();
 const empty=sizeOf<[0]int64>()>0 && sizeOf<{}>()>0;
 return x+sizes[0]+sizes[1]+sizes[2]+sizes[3]+sizes[4]+sizeOf<Row>()+alignOf<Row>()+recordSize+alignment
  +sizeOf<[2][3]uint16>()+alignOf<[2][3]uint16>()+(empty?1:0);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendLayoutQueriesDifferential(t *testing.T) {
	// This native differential checks layouts shared by Go and the test C++ ABI.
	// Empty C++ objects are checked for nonzero size, not equated with Go empties.
	type packet struct {
		count int64
		ready bool
	}
	total := int64(unsafe.Sizeof(uint8(0))+unsafe.Sizeof(int16(0))+unsafe.Sizeof(int32(0))+unsafe.Sizeof(int64(0))+unsafe.Sizeof(false)+unsafe.Sizeof([3]int64{})+unsafe.Alignof([3]int64{})+unsafe.Sizeof(packet{})+unsafe.Alignof(packet{})+unsafe.Sizeof([2][3]uint16{})+unsafe.Alignof([2][3]uint16{})) + 1
	checkScalarLoopDifferential(t, layoutQueriesSource, func(x int64) int64 { return x + total })
}

func TestCPPFrontendLayoutQueriesRejections(t *testing.T) {
	for _, query := range []string{`sizeOf<void>()`, `alignOf<Missing>()`, `sizeOf<(x:int64)=>int64>()`, `sizeOf<[1](x:int64)=>int64>()`, `alignOf<{cb:()=>int64}>()`, `sizeOf<int64>(1)`, `alignOf<[4097]int64>()`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{return `+query+`;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid layout query: %s", query)
		}
	}
}
