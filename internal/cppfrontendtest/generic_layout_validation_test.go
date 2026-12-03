package cppfrontendtest

import "testing"

func genericLayoutCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{
		{`function Layout<T extends number>(a:T):int64{return sizeOf<T>()+alignOf<[3]T>();}function result():int64{return Layout(float32(1.0));}`, false},
		{`function Layout<T extends integer,U extends floating>(a:T,b:U):int64{return offsetOf<{a:T,b:{a:U,b:T}}>(b.b);}function result():int64{return Layout(int8(1),2.0);}`, false},
		{`function Layout<T extends number=int64>():int64{return sizeOf<T>();}function result():int64{return Layout();}`, false},
	}
	for _, source := range []string{
		`function F<T>(a:T):int64{return sizeOf<T>();}`,
		`function F<T extends ordered>(a:T):int64{return alignOf<T>();}`,
		`function F<T extends comparable>(a:T):int64{return sizeOf<[2]T>();}`,
		`function F<T>(a:T):int64{return offsetOf<{a:uint8,b:T}>(b);}`,
		`function F<T extends number>(a:T):int64{return sizeOf<Array<T>>();}`,
		`function F<T extends number>(a:T):int64{return alignOf<{a:T,b:string}>();}`,
		`function F<T extends number>(a:T):int64{return sizeOf<()=>T>();}`,
		`function F<T extends number>(a:T):int64{return offsetOf<{a:T}>(missing);}`,
		`function F<T extends number>(a:T):int64{return offsetOf<{a:T}>(a.value);}`,
		`function F<T extends number>(a:T):int64{return sizeOf<T>(a);}`,
		`function F<T extends integer>(a:T):int64{return int64(bitCast<uint64>(a));}`,
		`function F<T extends integer>(a:T):T{return bitCast<T>(uint64(0));}`,
		`function F<T extends integer>(a:T):int64{const bytes=toBytesLE(a);return 0;}`,
		`function F<T extends integer>(a:T):int64{const bytes=toBytesBE(a);return 0;}`,
		`function F<T extends integer>(a:T):T{const bytes:[0]uint8=[];return fromBytesLE<T>(bytes);}`,
		`function F<T extends integer>(a:T):T{const bytes:[0]uint8=[];return fromBytesBE<T>(bytes);}`,
		`function F<T extends number>(a:T):int64{return sizeOf<[4097]T>();}`,
	} {
		cases = append(cases, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return cases
}

func testGenericLayoutMemory(t *testing.T) {
	cases := genericLayoutCompilerInputs()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d compiler inputs: three accepted and %d normally rejected", len(cases), len(cases)-3)
}
