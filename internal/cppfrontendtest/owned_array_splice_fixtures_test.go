package cppfrontendtest

import (
	"reflect"
	"strconv"
	"strings"
)

func ownedArraySpliceFiles(methods bool) map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		r := []string{"$T", f.name}
		for i, v := range f.items {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			r = append(r, "$V"+strconv.Itoa(i), strings.ReplaceAll(v, "seed", seed))
		}
		body := `
function Edit$T(xs:Array<Box<$T>>,a:int64,b:int64,p:Box<$T>,q:Box<$T>):{ok:boolean;removed:Array<Box<$T>>}{return arrayBoxSplice(xs,a,b,p,q);}
function Splice$T(x:uint64,y:uint64,n:int64,a:int64,b:int64,c:int64):{counts:[9]int64;flags:boolean;values:[50]$T}{
 const va:$T=$V0;const vz:$T=$V1;const vb:$T=$V2;const vn:$T=$V3;const vo:$T=$V4;
 const initial:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];let xs=slice(initial,0,n);const reserved=arrayBoxReserve(xs,16);const cap=arrayBoxCapacity(xs);
 const first=Edit$T(xs,a,b,box(vb),box(vn));const afterFirst=len(xs);const removedFirst=len(first.removed);
 const a0=xs.read(0).value;const a1=xs.read(1).value;const a2=xs.read(2).value;const a3=xs.read(3).value;const a4=xs.read(4).value;const a5=xs.read(5).value;const a6=xs.read(6).value;
 const r0=first.removed.read(0).value;const r1=first.removed.read(1).value;const r2=first.removed.read(2).value;const r3=first.removed.read(3).value;const r4=first.removed.read(4).value;
 const second=arrayBoxSplice(xs,c,-9223372036854775808,box(va));const afterSecond=len(xs);const removedSecond=len(second.removed);
 const s0=xs.read(0).value;const s1=xs.read(1).value;const s2=xs.read(2).value;const s3=xs.read(3).value;const s4=xs.read(4).value;const s5=xs.read(5).value;const s6=xs.read(6).value;const s7=xs.read(7).value;
 const third=arrayBoxSplice(xs,b,a);const afterThird=len(xs);const removedThird=len(third.removed);
 const t0=xs.read(0).value;const t1=xs.read(1).value;const t2=xs.read(2).value;const t3=xs.read(3).value;const t4=xs.read(4).value;const t5=xs.read(5).value;const t6=xs.read(6).value;const t7=xs.read(7).value;
 const u0=third.removed.read(0).value;const u1=third.removed.read(1).value;const u2=third.removed.read(2).value;const u3=third.removed.read(3).value;const u4=third.removed.read(4).value;const u5=third.removed.read(5).value;const u6=third.removed.read(6).value;const u7=third.removed.read(7).value;
 const tail=arrayBoxSplice(xs,-1);const afterTail=len(xs);const removedTail=len(tail.removed);
 const v0=xs.read(0).value;const v1=xs.read(1).value;const v2=xs.read(2).value;const v3=xs.read(3).value;const v4=xs.read(4).value;const v5=xs.read(5).value;const v6=xs.read(6).value;const v7=xs.read(7).value;const last=tail.removed.read(0).value;
 const empty=arrayBoxSplice(xs,9223372036854775807,-9223372036854775808);
 return {counts:[afterFirst,removedFirst,afterSecond,removedSecond,afterThird,removedThird,afterTail,removedTail,len(empty.removed)],flags:reserved&&first.ok&&second.ok&&third.ok&&tail.ok&&empty.ok&&arrayBoxCapacity(xs)==cap&&len(xs)==afterTail,
 values:[a0,a1,a2,a3,a4,a5,a6,r0,r1,r2,r3,r4,s0,s1,s2,s3,s4,s5,s6,s7,t0,t1,t2,t3,t4,t5,t6,t7,u0,u1,u2,u3,u4,u5,u6,u7,v0,v1,v2,v3,v4,v5,v6,v7,last,first.removed.read(0).value,first.removed.read(1).value,first.removed.read(2).value,first.removed.read(3).value,first.removed.read(4).value]};
}
`
		if methods {
			body = strings.ReplaceAll(body, "arrayBoxSplice(xs,", "xs.splice(")
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Independent Go pointer-slice construction models removal and insertion without
// sharing the generated C++ erase/append/rotate implementation.
func ownedArraySpliceOracle(f collectionFixture, in ownedArrayRangeInput, n int) ([]int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	box := func(v collectionValue) *collectionValue { return &v }
	xs := []*collectionValue{box(x[0]), box(x[1]), box(y[2]), box(x[3]), box(x[4])}[:n]
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	splice := func(start int64, count *int64, inserted ...*collectionValue) []*collectionValue {
		at := len(xs)
		if start < 0 {
			if start < -int64(len(xs)) {
				at = 0
			} else {
				at = len(xs) + int(start)
			}
		} else if start < int64(len(xs)) {
			at = int(start)
		}
		del := len(xs) - at
		if count != nil {
			if *count <= 0 {
				del = 0
			} else if *count < int64(del) {
				del = int(*count)
			}
		}
		removed := append([]*collectionValue(nil), xs[at:at+del]...)
		next := append([]*collectionValue(nil), xs[:at]...)
		next = append(next, inserted...)
		xs = append(next, xs[at+del:]...)
		return removed
	}
	var values []collectionValue
	save := func(items []*collectionValue, limit int) {
		for i := 0; i < limit; i++ {
			v := zero
			if i < len(items) {
				v = *items[i]
			}
			values = append(values, v)
		}
	}
	first := splice(in.a, &in.b, box(y[2]), box(x[3]))
	counts := []int{len(xs), len(first)}
	save(xs, 7)
	save(first, 5)
	negative := int64(-9223372036854775808)
	second := splice(in.c, &negative, box(x[0]))
	counts = append(counts, len(xs), len(second))
	save(xs, 8)
	third := splice(in.b, &in.a)
	counts = append(counts, len(xs), len(third))
	save(xs, 8)
	save(third, 8)
	tail := splice(-1, nil)
	counts = append(counts, len(xs), len(tail))
	save(xs, 8)
	save(tail, 1)
	empty := splice(9223372036854775807, &negative)
	counts = append(counts, len(empty))
	save(first, 5)
	return counts, values
}
