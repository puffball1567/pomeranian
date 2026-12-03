package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayFoldFiles() map[string]string {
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
type Stats$T={count:int64;hash:uint64;last:$T};
function Hash$T(xs:Array<Box<$T>>,needle:$T,seed:uint64):[2]uint64{
 const target=needle;const step=(a:uint64,v:$T,i:int64):uint64=>a*uint64(131)+uint64(i)+(v==target?uint64(17):uint64(3));
 return [arrayBoxReduce(xs,step,seed),arrayBoxReduceRight(xs,step,seed)];
}
function Fold$T(x:uint64,y:uint64,n:int64):{hashes:[4]uint64;counts:[2]int64;flags:boolean;values:[9]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 const initial:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];
 let prepared=slice(initial,0,n);const reserved=arrayBoxReserve(prepared,16);const capacity=arrayBoxCapacity(prepared);const xs=prepared;
 const seedValue=vb;const target=vb;const hashes=Hash$T(xs,target,x);
 const last=(a:$T,v:$T):$T=>v;
 const left=arrayBoxReduce(xs,last,seedValue);const right=arrayBoxReduceRight(xs,last,seedValue);
 const seed:Stats$T={count:0,hash:x,last:seedValue};
 const step=(a:Stats$T,v:$T,i:int64):Stats$T=>({count:a.count+1,hash:a.hash*uint64(131)+uint64(i)+(v==target?uint64(17):uint64(3)),last:v});
 const rl=arrayBoxReduce(xs,step,seed);const rr=arrayBoxReduceRight(xs,step,seed);
 return {hashes:[hashes[0],hashes[1],rl.hash,rr.hash],counts:[rl.count,rr.count],flags:reserved&&capacity>=16&&arrayBoxCapacity(xs)==capacity&&len(xs)==n&&seed.count==0&&seed.hash==x,values:[left,right,rl.last,rr.last,arrayBoxRead(xs,0).value,arrayBoxRead(xs,1).value,arrayBoxRead(xs,2).value,arrayBoxRead(xs,3).value,arrayBoxRead(xs,4).value]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Independent Go folds traverse ordinary payload values in each direction.
// The accumulator hash uses Go's unsigned wrapping; floats are only compared
// or copied, retaining NaN and signed-zero payload bits without arithmetic.
func ownedArrayFoldOracle(f collectionFixture, x, y uint64, n int) ([]uint64, []collectionValue) {
	a, b := f.values(x), f.values(y)
	values := []collectionValue{a[0], a[1], b[2], a[3], a[4]}
	left, right := x, x
	lv, rv := b[2], b[2]
	for i := 0; i < n; i++ {
		delta := uint64(3)
		if values[i].value == b[2].value {
			delta = 17
		}
		left = left*131 + uint64(i) + delta
		lv = values[i]
	}
	for i := n - 1; i >= 0; i-- {
		delta := uint64(3)
		if values[i].value == b[2].value {
			delta = 17
		}
		right = right*131 + uint64(i) + delta
		rv = values[i]
	}
	out := []collectionValue{lv, rv, lv, rv}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(a[0].value)).Interface())
	for i := 0; i < 5; i++ {
		v := zero
		if i < n {
			v = values[i]
		}
		out = append(out, v)
	}
	return []uint64{left, right, left, right}, out
}
