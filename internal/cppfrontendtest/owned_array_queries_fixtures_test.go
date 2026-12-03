package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayQueryFiles() map[string]string {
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
function First$T(xs:Array<Box<$T>>,needle:$T,a:int64,b:int64):int64{const target=needle;const lower=a;const upper=b;return arrayBoxFindIndex(xs,(v:$T,i:int64):boolean=>v==target&&i>=lower&&i<upper);}
function Last$T(xs:Array<Box<$T>>,needle:$T,a:int64,b:int64):int64{const target=needle;const lower=a;const upper=b;return arrayBoxFindLastIndex(xs,(v:$T,i:int64):boolean=>v==target&&i>=lower&&i<upper);}
function Some$T(xs:Array<Box<$T>>,needle:$T,a:int64,b:int64):boolean{const target=needle;const lower=a;const upper=b;return arrayBoxSome(xs,(v:$T,i:int64):boolean=>v==target&&i>=lower&&i<upper);}
function Every$T(xs:Array<Box<$T>>,needle:$T,a:int64,b:int64):boolean{const target=needle;const lower=a;const upper=b;return arrayBoxEvery(xs,(v:$T,i:int64):boolean=>v==target&&i>=lower&&i<upper);}
function Query$T(x:uint64,y:uint64,n:int64,a:int64,b:int64):{results:[12]int64;flags:boolean;values:[5]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 const initial:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];
 let prepared=slice(initial,0,n);const reserved=arrayBoxReserve(prepared,16);const cap=arrayBoxCapacity(prepared);const xs=prepared;
 const lower=a;const upper=b;const target=vb;
 const first=First$T(xs,target,lower,upper);const last=Last$T(xs,target,lower,upper);const anyMatch=Some$T(xs,target,lower,upper);const allMatch=Every$T(xs,target,lower,upper);
 const p=(v:$T):boolean=>v==target;
 const pfirst=arrayBoxFindIndex(xs,p);const plast=arrayBoxFindLastIndex(xs,p);const psome=arrayBoxSome(xs,p);const pevery=arrayBoxEvery(xs,p);
 const absent=arrayBoxFindIndex(xs,(v:$T):boolean=>false);const final=arrayBoxFindLastIndex(xs,(v:$T):boolean=>true);
 const none=arrayBoxSome(xs,(v:$T):boolean=>false);const all=arrayBoxEvery(xs,(v:$T):boolean=>true);
 return {results:[first,last,anyMatch?1:0,allMatch?1:0,pfirst,plast,psome?1:0,pevery?1:0,absent,final,none?1:0,all?1:0],flags:reserved&&cap>=16&&arrayBoxCapacity(xs)==cap&&len(xs)==n,values:[arrayBoxRead(xs,0).value,arrayBoxRead(xs,1).value,arrayBoxRead(xs,2).value,arrayBoxRead(xs,3).value,arrayBoxRead(xs,4).value]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Handwritten Go queries use ordinary independent payloads. Float equality
// intentionally leaves NaNs unequal, matching the explicit source predicate.
func ownedArrayQueryOracle(f collectionFixture, in ownedArrayCrossInput, n int) ([]int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	values := []collectionValue{x[0], x[1], y[2], x[3], x[4]}
	xs := values[:n]
	query := func(indexed bool) []int {
		first, last := -1, -1
		every := 1
		for i, v := range xs {
			match := v.value == y[2].value && (!indexed || int64(i) >= in.a && int64(i) < in.b)
			if match {
				if first < 0 {
					first = i
				}
				last = i
			} else {
				every = 0
			}
		}
		some := 0
		if first >= 0 {
			some = 1
		}
		return []int{first, last, some, every}
	}
	results := append(query(true), query(false)...)
	results = append(results, -1, n-1, 0, 1)
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	out := make([]collectionValue, 5)
	for i := range out {
		out[i] = zero
		if i < n {
			out[i] = values[i]
		}
	}
	return results, out
}
