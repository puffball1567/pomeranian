package cppfrontendtest

import (
	"math"
	"reflect"
	"strconv"
	"strings"
)

type ownedArrayRangeInput struct {
	x, y    uint64
	a, b, c int64
}

func ownedArrayRangeInputs() []ownedArrayRangeInput {
	positions := []int64{math.MinInt64, -7, -5, -3, -1, 0, 1, 2, 3, 4, 5, 7, math.MaxInt64}
	var rows []ownedArrayRangeInput
	for i, v := range nestedStorageInputs() {
		rows = append(rows, ownedArrayRangeInput{v[0], v[1], positions[i%len(positions)], positions[i/len(positions)%len(positions)], positions[(i*7+i/len(positions))%len(positions)]})
	}
	return rows
}
func ownedArrayRangeFiles(methods bool) map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		r := []string{"$T", f.name}
		for i, item := range f.items {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			r = append(r, "$V"+strconv.Itoa(i), strings.ReplaceAll(item, "seed", seed))
		}
		body := `
function Fill$T(xs:Array<Box<$T>>,v:$T,a:int64,b:int64):int64{return arrayBoxFill(xs,v,a,b);}
function Copy$T(xs:Array<Box<$T>>,to:int64,a:int64,b:int64):int64{return arrayBoxCopyWithin(xs,to,a,b);}
function Reverse$T(xs:Array<Box<$T>>):int64{return arrayBoxReverse(xs);}
function Ranges$T(x:uint64,y:uint64,n:int64,a:int64,b:int64,c:int64):{counts:[8]int64;flags:boolean;values:[35]$T}{
 const va:$T=$V0;const vz:$T=$V1;const vb:$T=$V2;const vn:$T=$V3;const vo:$T=$V4;
 const initial:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];let xs=slice(initial,0,n);const reserved=arrayBoxReserve(xs,16);const cap=arrayBoxCapacity(xs);
 const f=Fill$T(xs,vb,a,b);const f0=xs.read(0).value;const f1=xs.read(1).value;const f2=xs.read(2).value;const f3=xs.read(3).value;const f4=xs.read(4).value;
 const copy=Copy$T(xs,b,a,c);const c0=xs.read(0).value;const c1=xs.read(1).value;const c2=xs.read(2).value;const c3=xs.read(3).value;const c4=xs.read(4).value;
 const rev=Reverse$T(xs);const r0=xs.read(0).value;const r1=xs.read(1).value;const r2=xs.read(2).value;const r3=xs.read(3).value;const r4=xs.read(4).value;
 const back=arrayBoxCopyWithin(xs,1,0);const b0=xs.read(0).value;const b1=xs.read(1).value;const b2=xs.read(2).value;const b3=xs.read(3).value;const b4=xs.read(4).value;
 const forward=arrayBoxCopyWithin(xs,0,1);const d0=xs.read(0).value;const d1=xs.read(1).value;const d2=xs.read(2).value;const d3=xs.read(3).value;const d4=xs.read(4).value;
 const all=arrayBoxFill(xs,va);const a0=xs.read(0).value;const a1=xs.read(1).value;const a2=xs.read(2).value;const a3=xs.read(3).value;const a4=xs.read(4).value;
 const tail=arrayBoxFill(xs,vb,-1);const t0=xs.read(0).value;const t1=xs.read(1).value;const t2=xs.read(2).value;const t3=xs.read(3).value;const t4=xs.read(4).value;
 const self=arrayBoxCopyWithin(xs,0,0);
 return {counts:[f,copy,rev,back,forward,all,tail,self],flags:reserved&&arrayBoxCapacity(xs)==cap&&len(xs)==n,values:[f0,f1,f2,f3,f4,c0,c1,c2,c3,c4,r0,r1,r2,r3,r4,b0,b1,b2,b3,b4,d0,d1,d2,d3,d4,a0,a1,a2,a3,a4,t0,t1,t2,t3,t4]};
}
`
		if methods {
			body = strings.NewReplacer("arrayBoxFill(xs,", "xs.fill(", "arrayBoxCopyWithin(xs,", "xs.copyWithin(", "arrayBoxReverse(xs)", "xs.reverse()").Replace(body)
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Go slice copy supplies independent overlapping-copy semantics. Payload values
// are separate ordinary values; no generated C++ range helper is shared.
func ownedArrayRangeOracle(f collectionFixture, in ownedArrayRangeInput, n int) ([]int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	xs := append([]collectionValue(nil), []collectionValue{x[0], x[1], y[2], x[3], x[4]}[:n]...)
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	offset := func(p int64) int {
		if p < 0 {
			if p < -int64(n) {
				return 0
			}
			return n + int(p)
		}
		if p > int64(n) {
			return n
		}
		return int(p)
	}
	fill := func(v collectionValue, a, b int64) int {
		first, last := offset(a), offset(b)
		if first >= last {
			return 0
		}
		for i := first; i < last; i++ {
			xs[i] = v
		}
		return last - first
	}
	within := func(to, a, b int64) int {
		target, first, last := offset(to), offset(a), offset(b)
		if first >= last {
			return 0
		}
		count := last - first
		if count > n-target {
			count = n - target
		}
		copy(xs[target:target+count], xs[first:first+count])
		return count
	}
	var counts []int
	var values []collectionValue
	save := func() {
		for i := 0; i < 5; i++ {
			v := zero
			if i < n {
				v = xs[i]
			}
			values = append(values, v)
		}
	}
	counts = append(counts, fill(y[2], in.a, in.b))
	save()
	counts = append(counts, within(in.b, in.a, in.c))
	save()
	for i, j := 0, len(xs)-1; i < j; i, j = i+1, j-1 {
		xs[i], xs[j] = xs[j], xs[i]
	}
	counts = append(counts, n)
	save()
	counts = append(counts, within(1, 0, int64(n)))
	save()
	counts = append(counts, within(0, 1, int64(n)))
	save()
	counts = append(counts, fill(x[0], 0, int64(n)))
	save()
	counts = append(counts, fill(y[2], -1, int64(n)))
	save()
	counts = append(counts, within(0, 0, int64(n)))
	return counts, values
}
