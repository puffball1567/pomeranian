package cppfrontendtest

import (
	"math"
	"reflect"
	"strings"
)

type ownedArrayCrossInput struct {
	x, y uint64
	a, b int64
}

func ownedArrayCrossInputs() []ownedArrayCrossInput {
	positions := []int64{math.MinInt64, -1, 0, 1, 2, 3, math.MaxInt64}
	var out []ownedArrayCrossInput
	for i, row := range nestedStorageInputs() {
		out = append(out, ownedArrayCrossInput{row[0], row[1], positions[i%len(positions)], positions[i/len(positions)%len(positions)]})
	}
	return out
}

func ownedArrayCrossFiles() map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		replacements := []string{"$T", f.name}
		for i, name := range []string{"$A", "$Z", "$B", "$N", "$O"} {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			replacements = append(replacements, name, strings.ReplaceAll(f.items[i], "seed", seed))
		}
		source.WriteString(strings.NewReplacer(replacements...).Replace(`
function Transfer$T(d:Array<Box<$T>>,s:Array<Box<$T>>,i:int64):boolean{return arrayBoxTransfer(d,s,i);}
function All$T(d:Array<Box<$T>>,s:Array<Box<$T>>):boolean{return arrayBoxTransferAll(d,s);}
function Exchange$T(d:Array<Box<$T>>,s:Array<Box<$T>>,i:int64,j:int64):boolean{return arrayBoxExchange(d,s,i,j);}
function Reserve$T(d:Array<Box<$T>>,n:int64):boolean{return arrayBoxReserve(d,n);}
function Capacity$T(d:Array<Box<$T>>):int64{return arrayBoxCapacity(d);}
function Cross$T(x:uint64,y:uint64,a:int64,b:int64):{flags:uint64;target:int64;source:int64;values:[26]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 let d:Array<Box<$T>>=[box(va),box(vz)];let s:Array<Box<$T>>=[box(vb),box(vn),box(vo)];
 const rd=Reserve$T(d,16);const rs=Reserve$T(s,16);
 const dc=Capacity$T(d);const sc=Capacity$T(s);const enough=dc>=16&&sc>=16;
 const neg=Reserve$T(d,-9223372036854775808);const big=arrayBoxReserve(s,uint64(18446744073709551615));
 const ex=Exchange$T(d,s,a,b);
 const e0=arrayBoxRead(d,0).value;const e1=arrayBoxRead(d,1).value;
 const e2=arrayBoxRead(s,0).value;const e3=arrayBoxRead(s,1).value;const e4=arrayBoxRead(s,2).value;
 const tr=Transfer$T(d,s,b);const target=len(d);const source=len(s);
 const t0=arrayBoxRead(d,0).value;const t1=arrayBoxRead(d,1).value;const t2=arrayBoxRead(d,2).value;const t3=arrayBoxRead(d,3).value;const t4=arrayBoxRead(d,4).value;
 const t5=arrayBoxRead(s,0).value;const t6=arrayBoxRead(s,1).value;const t7=arrayBoxRead(s,2).value;const t8=arrayBoxRead(s,3).value;const t9=arrayBoxRead(s,4).value;
 const all=All$T(d,s);
 const p0=arrayBoxRead(d,0).value;const p1=arrayBoxRead(d,1).value;const p2=arrayBoxRead(d,2).value;const p3=arrayBoxRead(d,3).value;const p4=arrayBoxRead(d,4).value;const p5=arrayBoxRead(s,0).value;
 const self=arrayBoxTransfer(d,d,0);const selfAll=arrayBoxTransferAll(d,d);const selfEx=arrayBoxExchange(d,d,0,4);
 const q0=arrayBoxRead(d,0).value;const q1=arrayBoxRead(d,1).value;const q2=arrayBoxRead(d,2).value;const q3=arrayBoxRead(d,3).value;const q4=arrayBoxRead(d,4).value;
 const empty=Transfer$T(d,s,0);const emptyEx=Exchange$T(d,s,0,0);const emptyAll=All$T(d,s);
 const stable=Capacity$T(d)==dc&&Capacity$T(s)==sc;
 const flags:uint64=(rd?uint64(1):uint64(0))|(rs?uint64(2):uint64(0))|(enough?uint64(4):uint64(0))|(!neg?uint64(8):uint64(0))|(!big?uint64(16):uint64(0))|(ex?uint64(32):uint64(0))|(tr?uint64(64):uint64(0))|(all?uint64(128):uint64(0))|(!self?uint64(256):uint64(0))|(!selfAll?uint64(512):uint64(0))|(selfEx?uint64(1024):uint64(0))|(!empty?uint64(2048):uint64(0))|(!emptyEx?uint64(4096):uint64(0))|(emptyAll?uint64(8192):uint64(0))|(stable?uint64(16384):uint64(0));
 return {flags:flags,target:target,source:source,values:[e0,e1,e2,e3,e4,t0,t1,t2,t3,t4,t5,t6,t7,t8,t9,p0,p1,p2,p3,p4,p5,q0,q1,q2,q3,q4]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Go pointer slices model owner identity and ordering independently of C++
// unique-owner movement, vector erasure and reserve/growth implementation.
func ownedArrayCrossOracle(f collectionFixture, in ownedArrayCrossInput) (uint64, int, int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	box := func(v collectionValue) *collectionValue { return &v }
	d := []*collectionValue{box(x[0]), box(x[1])}
	s := []*collectionValue{box(y[2]), box(x[3]), box(x[4])}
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
	flags := uint64(32767 - 32 - 64)
	valid := func(i int64, size int) bool { return i >= 0 && uint64(i) < uint64(size) }
	if valid(in.a, len(d)) && valid(in.b, len(s)) {
		d[in.a], s[in.b] = s[in.b], d[in.a]
		flags |= 32
	}
	values := append(snapshot(d, 2), snapshot(s, 3)...)
	if valid(in.b, len(s)) {
		d = append(d, s[in.b])
		s = append(s[:in.b], s[in.b+1:]...)
		flags |= 64
	}
	dn, sn := len(d), len(s)
	values = append(values, snapshot(d, 5)...)
	values = append(values, snapshot(s, 5)...)
	d = append(d, s...)
	s = nil
	values = append(values, snapshot(d, 5)...)
	values = append(values, snapshot(s, 1)...)
	d[0], d[4] = d[4], d[0]
	values = append(values, snapshot(d, 5)...)
	return flags, dn, sn, values
}
