package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayCallbackFiles() map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		r := []string{"$T", f.name, "$R", strings.ReplaceAll(f.items[0], "seed", "y")}
		for i, name := range []string{"$A", "$Z", "$B", "$N", "$O"} {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			r = append(r, name, strings.ReplaceAll(f.items[i], "seed", seed))
		}
		source.WriteString(strings.NewReplacer(r...).Replace(`
function Visit$T(x:uint64,y:uint64,a:int64,b:int64):{counts:[7]int64;flags:boolean;values:[10]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;const replacement:$T=$R;
 let xs:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];
 const prepared=arrayBoxReserve(xs,16);const cap=arrayBoxCapacity(xs);
 const lower=a;const upper=b;const predicate=(v:$T,i:int64):boolean=>i>=lower&&i<upper;
 const before=arrayBoxCountIf(xs,predicate);
 const update=(v:$T,i:int64):$T=>i%2==0?replacement:v;
 const changed=arrayBoxTransform(xs,update);
 const p0=arrayBoxRead(xs,0).value;const p1=arrayBoxRead(xs,1).value;const p2=arrayBoxRead(xs,2).value;const p3=arrayBoxRead(xs,3).value;const p4=arrayBoxRead(xs,4).value;
 const removed=arrayBoxRetain(xs,predicate);const remaining=len(xs);
 const after=arrayBoxCountIf(xs,(v:$T,i:int64):boolean=>i%2==0);
 const q0=arrayBoxRead(xs,0).value;const q1=arrayBoxRead(xs,1).value;const q2=arrayBoxRead(xs,2).value;const q3=arrayBoxRead(xs,3).value;const q4=arrayBoxRead(xs,4).value;
 const all=arrayBoxRetain(xs,(v:$T):boolean=>false);
 const e0=arrayBoxTransform(xs,update);const e1=arrayBoxRetain(xs,predicate);const e2=arrayBoxCountIf(xs,predicate);const empty=e0+e1+e2;
 return {counts:[before,changed,removed,remaining,after,all,empty],flags:prepared&&cap>=16&&arrayBoxCapacity(xs)==cap&&len(xs)==0,values:[p0,p1,p2,p3,p4,q0,q1,q2,q3,q4]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Go pointer slices update payloads in existing objects and independently
// select survivors by original index; no C++ compaction model is shared.
func ownedArrayCallbackOracle(f collectionFixture, in ownedArrayCrossInput) ([]int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	box := func(v collectionValue) *collectionValue { return &v }
	items := []*collectionValue{box(x[0]), box(x[1]), box(y[2]), box(x[3]), box(x[4])}
	before := 0
	for i := range items {
		if int64(i) >= in.a && int64(i) < in.b {
			before++
		}
	}
	var values []collectionValue
	for i, p := range items {
		if i%2 == 0 {
			*p = y[0]
		}
		values = append(values, *p)
	}
	var kept []*collectionValue
	for i, p := range items {
		if int64(i) >= in.a && int64(i) < in.b {
			kept = append(kept, p)
		}
	}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	for i := 0; i < 5; i++ {
		v := zero
		if i < len(kept) {
			v = *kept[i]
		}
		values = append(values, v)
	}
	return []int{before, 5, 5 - len(kept), len(kept), (len(kept) + 1) / 2, len(kept), 0}, values
}
