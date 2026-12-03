package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayInsertFiles() map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		r := []string{"$T", f.name}
		for i, name := range []string{"$A", "$Z", "$B", "$N", "$O"} {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			r = append(r, name, strings.ReplaceAll(f.items[i], "seed", seed))
		}
		source.WriteString(strings.NewReplacer(r...).Replace(`
function Push$T(d:Array<Box<$T>>,v:Box<$T>):boolean{return arrayBoxPush(d,v);}
function Insert$T(d:Array<Box<$T>>,i:int64,v:Box<$T>):boolean{return arrayBoxInsert(d,i,v);}
function Range$T(d:Array<Box<$T>>,s:Array<Box<$T>>,a:int64,n:int64):boolean{return arrayBoxTransferRange(d,s,a,n);}
function Build$T(x:uint64,y:uint64,a:int64,b:int64):{flags:uint64;target:int64;source:int64;values:[14]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 let d:Array<Box<$T>>=[box(va),box(vz)];let s:Array<Box<$T>>=[box(vb),box(va),box(vz)];
 const rd=arrayBoxReserve(d,16);const rs=arrayBoxReserve(s,16);
 const dc=arrayBoxCapacity(d);const sc=arrayBoxCapacity(s);
 const pushed=Push$T(d,box(vn));const inserted=Insert$T(d,a,box(vo));
 const v0=arrayBoxRead(d,0).value;const v1=arrayBoxRead(d,1).value;const v2=arrayBoxRead(d,2).value;const v3=arrayBoxRead(d,3).value;
 const moved=Range$T(d,s,a,b);
 const target=len(d);const source=len(s);
 const w0=arrayBoxRead(d,0).value;const w1=arrayBoxRead(d,1).value;const w2=arrayBoxRead(d,2).value;const w3=arrayBoxRead(d,3).value;const w4=arrayBoxRead(d,4).value;const w5=arrayBoxRead(d,5).value;const w6=arrayBoxRead(d,6).value;
 const w7=arrayBoxRead(s,0).value;const w8=arrayBoxRead(s,1).value;const w9=arrayBoxRead(s,2).value;
 const empty=arrayBoxTransferRange(d,s,len(s),0);
 const self=arrayBoxTransferRange(d,d,0,0);
 const neg=arrayBoxTransferRange(d,s,0,-9223372036854775808);
 const huge=arrayBoxTransferRange(d,s,uint64(18446744073709551615),uint8(0));
 const stable=arrayBoxCapacity(d)==dc&&arrayBoxCapacity(s)==sc;
 const flags:uint64=(rd?uint64(1):uint64(0))|(rs?uint64(2):uint64(0))|(pushed?uint64(4):uint64(0))|(inserted?uint64(8):uint64(0))|(moved?uint64(16):uint64(0))|(empty?uint64(32):uint64(0))|(!self?uint64(64):uint64(0))|(!neg?uint64(128):uint64(0))|(!huge?uint64(256):uint64(0))|(stable?uint64(512):uint64(0));
 return {flags:flags,target:target,source:source,values:[v0,v1,v2,v3,w0,w1,w2,w3,w4,w5,w6,w7,w8,w9]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// This oracle uses Go pointer slices, independently of vector insertion/erasure.
func ownedArrayInsertOracle(f collectionFixture, in ownedArrayCrossInput) (uint64, int, int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	box := func(v collectionValue) *collectionValue { return &v }
	d := []*collectionValue{box(x[0]), box(x[1]), box(x[3])}
	s := []*collectionValue{box(y[2]), box(x[0]), box(x[1])}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	snapshot := func(xs []*collectionValue, n int) []collectionValue {
		out := make([]collectionValue, n)
		for i := range out {
			out[i] = zero
			if i < len(xs) {
				out[i] = *xs[i]
			}
		}
		return out
	}
	flags := uint64(1023 - 8 - 16)
	if in.a >= 0 && in.a <= int64(len(d)) {
		at := int(in.a)
		next := append([]*collectionValue{}, d[:at]...)
		next = append(next, box(x[4]))
		d = append(next, d[at:]...)
		flags |= 8
	}
	values := snapshot(d, 4)
	if in.a >= 0 && in.b >= 0 && in.a <= int64(len(s)) && in.b <= int64(len(s))-in.a {
		first, last := int(in.a), int(in.a+in.b)
		d = append(d, s[first:last]...)
		s = append(s[:first], s[last:]...)
		flags |= 16
	}
	values = append(values, snapshot(d, 7)...)
	values = append(values, snapshot(s, 3)...)
	return flags, len(d), len(s), values
}
