package cppfrontendtest

import (
	"reflect"
	"strconv"
	"strings"
)

func ownedArrayPredicateFiles(methods bool) map[string]string {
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
function Take$T(xs:Array<Box<$T>>,a:int64,b:int64,needle:$T):Array<Box<$T>>{const lower=a;const upper=b;const selected=needle;return arrayBoxExtractIf(xs,(v:$T,i:int64):boolean=>i>=lower&&i<upper&&v==selected);}
function Drop$T(xs:Array<Box<$T>>,c:int64,needle:$T):int64{const threshold=c;const selected=needle;return arrayBoxRemoveIf(xs,(v:$T,i:int64):boolean=>i>=threshold&&v!=selected);}
function Predicates$T(x:uint64,y:uint64,n:int64,a:int64,b:int64,c:int64):{counts:[8]int64;flags:boolean;values:[25]$T}{
 const needle:$T=$V2;const initial:Array<Box<$T>>=[box($V0),box($V1),box(needle),box($V3),box($V4)];let xs=slice(initial,0,n);const prepared=arrayBoxReserve(xs,16);const cap=arrayBoxCapacity(xs);
 const picked=Take$T(xs,a,b,needle);const first=len(xs);
 const s0=xs.read(0).value;const s1=xs.read(1).value;const s2=xs.read(2).value;const s3=xs.read(3).value;const s4=xs.read(4).value;
 const p0=picked.read(0).value;const p1=picked.read(1).value;const p2=picked.read(2).value;const p3=picked.read(3).value;const p4=picked.read(4).value;
 const removed=Drop$T(xs,c,needle);const second=len(xs);
 const t0=xs.read(0).value;const t1=xs.read(1).value;const t2=xs.read(2).value;const t3=xs.read(3).value;const t4=xs.read(4).value;
 const rest=arrayBoxExtractIf(xs,(v:$T):boolean=>true);
 const r0=rest.read(0).value;const r1=rest.read(1).value;const r2=rest.read(2).value;const r3=rest.read(3).value;const r4=rest.read(4).value;
 const empty=arrayBoxExtractIf(xs,(v:$T):boolean=>true);const gone=arrayBoxRemoveIf(xs,(v:$T,i:int64):boolean=>true);
 return {counts:[len(picked),first,removed,second,len(rest),len(xs),len(empty),gone],flags:prepared&&arrayBoxCapacity(xs)==cap&&len(xs)==0,
 values:[s0,s1,s2,s3,s4,p0,p1,p2,p3,p4,t0,t1,t2,t3,t4,r0,r1,r2,r3,r4,picked.read(0).value,picked.read(1).value,picked.read(2).value,picked.read(3).value,picked.read(4).value]};
}
`
		if methods {
			body = strings.NewReplacer("arrayBoxExtractIf(xs,", "xs.extractIf(", "arrayBoxRemoveIf(xs,", "xs.removeIf(").Replace(body)
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Go pointer slices independently preserve selected and surviving owner order.
// Predicate values use ordinary equality, including IEEE NaN behavior.
func ownedArrayPredicateOracle(f collectionFixture, in ownedArrayRangeInput, n int) ([]int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	box := func(v collectionValue) *collectionValue { return &v }
	xs := []*collectionValue{box(x[0]), box(x[1]), box(y[2]), box(x[3]), box(x[4])}[:n]
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	var values []collectionValue
	save := func(items []*collectionValue) {
		for i := 0; i < 5; i++ {
			v := zero
			if i < len(items) {
				v = *items[i]
			}
			values = append(values, v)
		}
	}
	var picked, kept []*collectionValue
	for i, v := range xs {
		if int64(i) >= in.a && int64(i) < in.b && v.value == y[2].value {
			picked = append(picked, v)
		} else {
			kept = append(kept, v)
		}
	}
	xs = kept
	first := len(xs)
	save(xs)
	save(picked)
	kept = nil
	removed := 0
	for i, v := range xs {
		if int64(i) >= in.c && v.value != y[2].value {
			removed++
		} else {
			kept = append(kept, v)
		}
	}
	xs = kept
	second := len(xs)
	save(xs)
	rest := append([]*collectionValue(nil), xs...)
	xs = nil
	save(rest)
	save(picked)
	return []int{len(picked), first, removed, second, len(rest), len(xs), 0, 0}, values
}
