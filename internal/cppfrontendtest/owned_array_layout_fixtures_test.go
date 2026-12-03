package cppfrontendtest

import (
	"math"
	"reflect"
	"strings"
)

type ownedArrayLayoutInput struct {
	x, y            uint64
	from, to, count int64
}

func ownedArrayLayoutInputs() []ownedArrayLayoutInput {
	positions := []int64{math.MinInt64, -1, 0, 1, 2, 3, 4, 5, math.MaxInt64}
	counts := []int64{math.MinInt64, -1, 0, 1, 4, 5, 6, math.MaxInt64}
	var rows []ownedArrayLayoutInput
	for i, seed := range nestedStorageInputs() {
		rows = append(rows, ownedArrayLayoutInput{seed[0], seed[1], positions[i%len(positions)], positions[i/len(positions)%len(positions)], counts[(i*5+i/len(positions))%len(counts)]})
	}
	return rows
}

func ownedArrayLayoutFiles() map[string]string {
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
function Swap$T(xs:Array<Box<$T>>,a:int64,b:int64):boolean{return arrayBoxSwap(xs,a,b);}
function Move$T(xs:Array<Box<$T>>,a:int64,b:int64):boolean{return arrayBoxMove(xs,a,b);}
function Cut$T(xs:Array<Box<$T>>,n:int64):boolean{return arrayBoxTruncate(xs,n);}
function Clear$T(xs:Array<Box<$T>>):int64{return arrayBoxClear(xs);}
function Layout$T(x:uint64,y:uint64,a:int64,b:int64,n:int64):{flags:uint64;remaining:int64;removed:int64;values:[15]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 let xs:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];
 const swapped=Swap$T(xs,a,b);
 const s0=arrayBoxRead(xs,0).value;const s1=arrayBoxRead(xs,1).value;const s2=arrayBoxRead(xs,2).value;const s3=arrayBoxRead(xs,3).value;const s4=arrayBoxRead(xs,4).value;
 const moved=Move$T(xs,b,a);
 const m0=arrayBoxRead(xs,0).value;const m1=arrayBoxRead(xs,1).value;const m2=arrayBoxRead(xs,2).value;const m3=arrayBoxRead(xs,3).value;const m4=arrayBoxRead(xs,4).value;
 const cut=Cut$T(xs,n);
 const t0=arrayBoxRead(xs,0).value;const t1=arrayBoxRead(xs,1).value;const t2=arrayBoxRead(xs,2).value;const t3=arrayBoxRead(xs,3).value;const t4=arrayBoxRead(xs,4).value;
 const remaining=len(xs);const removed=Clear$T(xs);const again=Clear$T(xs);
 const badSwap=Swap$T(xs,0,0);const badMove=Move$T(xs,0,0);const zero=Cut$T(xs,0);const neg=Cut$T(xs,-1);
 const flags:uint64=(swapped?uint64(1):uint64(0))|(moved?uint64(2):uint64(0))|(cut?uint64(4):uint64(0))|(!badSwap?uint64(8):uint64(0))|(!badMove?uint64(16):uint64(0))|(again==0?uint64(32):uint64(0))|(zero?uint64(64):uint64(0))|(!neg?uint64(128):uint64(0))|(len(xs)==0?uint64(256):uint64(0));
 return {flags:flags,remaining:remaining,removed:removed,values:[s0,s1,s2,s3,s4,m0,m1,m2,m3,m4,t0,t1,t2,t3,t4]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Go pointers model owner identities; overlapping copy moves a pointer through
// the slice independently of C++ swap/rotate/erase implementation choices.
func ownedArrayLayoutOracle(f collectionFixture, in ownedArrayLayoutInput) (uint64, int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	initial := []collectionValue{x[0], x[1], y[2], x[3], x[4]}
	var xs []*collectionValue
	for _, v := range initial {
		value := v
		xs = append(xs, &value)
	}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	snapshot := func() []collectionValue {
		out := make([]collectionValue, 5)
		for i := range out {
			out[i] = zero
			if i < len(xs) {
				out[i] = *xs[i]
			}
		}
		return out
	}
	flags := uint64(504)
	valid := func(i int64) bool { return i >= 0 && uint64(i) < uint64(len(xs)) }
	if valid(in.from) && valid(in.to) {
		xs[in.from], xs[in.to] = xs[in.to], xs[in.from]
		flags |= 1
	}
	values := snapshot()
	from, to := in.to, in.from
	if valid(from) && valid(to) {
		held := xs[from]
		if from < to {
			copy(xs[from:to], xs[from+1:to+1])
		} else if to < from {
			copy(xs[to+1:from+1], xs[to:from])
		}
		xs[to] = held
		flags |= 2
	}
	values = append(values, snapshot()...)
	if in.count >= 0 && uint64(in.count) <= uint64(len(xs)) {
		xs = xs[:in.count]
		flags |= 4
	}
	values = append(values, snapshot()...)
	return flags, len(xs), values
}
