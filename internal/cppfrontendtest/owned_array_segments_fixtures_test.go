package cppfrontendtest

import (
	"reflect"
	"strconv"
	"strings"
)

func ownedArraySegmentFiles(methods bool) map[string]string {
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
function Extract$T(xs:Array<Box<$T>>,a:int64,b:int64):Array<Box<$T>>{return arrayBoxExtractRange(xs,a,b);}
function Erase$T(xs:Array<Box<$T>>,a:int64,b:int64):int64{return arrayBoxEraseRange(xs,a,b);}
function Rotate$T(xs:Array<Box<$T>>,a:int64):int64{return arrayBoxRotateAt(xs,a);}
function Segments$T(x:uint64,y:uint64,n:int64,a:int64,b:int64,c:int64):{counts:[9]int64;flags:boolean;values:[35]$T}{
 const initial:Array<Box<$T>>=[box($V0),box($V1),box($V2),box($V3),box($V4)];let xs=slice(initial,0,n);const reserved=arrayBoxReserve(xs,16);const cap=arrayBoxCapacity(xs);
 const rot=Rotate$T(xs,c);const r0=xs.read(0).value;const r1=xs.read(1).value;const r2=xs.read(2).value;const r3=xs.read(3).value;const r4=xs.read(4).value;
 const removed=Extract$T(xs,a,b);const after=len(xs);const x0=xs.read(0).value;const x1=xs.read(1).value;const x2=xs.read(2).value;const x3=xs.read(3).value;const x4=xs.read(4).value;
 const e0=removed.read(0).value;const e1=removed.read(1).value;const e2=removed.read(2).value;const e3=removed.read(3).value;const e4=removed.read(4).value;
 const erased=Erase$T(xs,b,a);const d0=xs.read(0).value;const d1=xs.read(1).value;const d2=xs.read(2).value;const d3=xs.read(3).value;const d4=xs.read(4).value;
 const tail=arrayBoxExtractRange(xs,-1);const afterTail=len(xs);const t0=xs.read(0).value;const t1=xs.read(1).value;const t2=xs.read(2).value;const t3=xs.read(3).value;const t4=xs.read(4).value;
 const v0=tail.read(0).value;const v1=tail.read(1).value;const v2=tail.read(2).value;const v3=tail.read(3).value;const v4=tail.read(4).value;
 const cleared=arrayBoxEraseRange(xs,0);const empty=arrayBoxExtractRange(xs,0);const emptyRot=arrayBoxRotateAt(xs,c);
 return {counts:[rot,len(removed),after,erased,len(tail),afterTail,cleared,len(empty),emptyRot],flags:reserved&&arrayBoxCapacity(xs)==cap&&len(xs)==0,
 values:[r0,r1,r2,r3,r4,x0,x1,x2,x3,x4,e0,e1,e2,e3,e4,d0,d1,d2,d3,d4,t0,t1,t2,t3,t4,v0,v1,v2,v3,v4,removed.read(0).value,removed.read(1).value,removed.read(2).value,removed.read(3).value,removed.read(4).value]};
}
`
		if methods {
			body = strings.NewReplacer("arrayBoxExtractRange(xs,", "xs.extract(", "arrayBoxEraseRange(xs,", "xs.erase(", "arrayBoxRotateAt(xs,", "xs.rotateAt(").Replace(body)
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Ordinary Go pointer slices model owners; partitioning preserves pointers and
// the rotated reference is built from two slice segments rather than C++ rotate.
func ownedArraySegmentOracle(f collectionFixture, in ownedArrayRangeInput, n int) ([]int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	box := func(v collectionValue) *collectionValue { return &v }
	xs := []*collectionValue{box(x[0]), box(x[1]), box(y[2]), box(x[3]), box(x[4])}[:n]
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	offset := func(p int64, size int) int {
		if p < 0 {
			if p < -int64(size) {
				return 0
			}
			return size + int(p)
		}
		if p > int64(size) {
			return size
		}
		return int(p)
	}
	partition := func(a, b int64) []*collectionValue {
		first, last := offset(a, len(xs)), offset(b, len(xs))
		if first >= last {
			return nil
		}
		removed := append([]*collectionValue(nil), xs[first:last]...)
		kept := append([]*collectionValue(nil), xs[:first]...)
		xs = append(kept, xs[last:]...)
		return removed
	}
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
	pivot := offset(in.c, len(xs))
	next := append([]*collectionValue(nil), xs[pivot:]...)
	xs = append(next, xs[:pivot]...)
	counts := []int{len(xs)}
	save(xs)
	removed := partition(in.a, in.b)
	counts = append(counts, len(removed), len(xs))
	save(xs)
	save(removed)
	erased := partition(in.b, in.a)
	counts = append(counts, len(erased))
	save(xs)
	tail := partition(-1, int64(len(xs)))
	counts = append(counts, len(tail), len(xs))
	save(xs)
	save(tail)
	cleared := partition(0, int64(len(xs)))
	empty := partition(0, int64(len(xs)))
	counts = append(counts, len(cleared), len(empty), len(xs))
	save(removed)
	return counts, values
}
