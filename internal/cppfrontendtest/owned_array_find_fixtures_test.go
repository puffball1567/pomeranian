package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayFindFiles() map[string]string {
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
function First$T(xs:Array<Box<$T>>,needle:$T,a:int64,b:int64):{ok:boolean;value:$T}{const target=needle;const lower=a;const upper=b;return arrayBoxFind(xs,(v:$T,i:int64):boolean=>v==target&&i>=lower&&i<upper);}
function Last$T(xs:Array<Box<$T>>,needle:$T,a:int64,b:int64):{ok:boolean;value:$T}{const target=needle;const lower=a;const upper=b;return arrayBoxFindLast(xs,(v:$T,i:int64):boolean=>v==target&&i>=lower&&i<upper);}
function QueryFind$T(x:uint64,y:uint64,n:int64,a:int64,b:int64):{oks:[6]boolean;flags:boolean;values:[15]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 const initial:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];
 let prepared=slice(initial,0,n);const reserved=arrayBoxReserve(prepared,16);const cap=arrayBoxCapacity(prepared);const xs=prepared;
 const lower=a;const upper=b;const target=vb;
 const first=First$T(xs,target,lower,upper);const last=Last$T(xs,target,lower,upper);
 const p=(v:$T,i:int64):boolean=>v==target&&i>=lower&&i<upper;
 const withDefault=arrayBoxFindOr(xs,p,va);const reverseDefault=arrayBoxFindLastOr(xs,p,vo);
 const any=arrayBoxFind(xs,(v:$T):boolean=>true);const final=arrayBoxFindLast(xs,(v:$T):boolean=>true);
 const absent=arrayBoxFind(xs,(v:$T):boolean=>false);const missing=arrayBoxFindLast(xs,(v:$T):boolean=>false);
 const fallback=arrayBoxFindOr(xs,(v:$T):boolean=>false,va);const reverseFallback=arrayBoxFindLastOr(xs,(v:$T):boolean=>false,vo);
 return {oks:[first.ok,last.ok,any.ok,final.ok,absent.ok,missing.ok],flags:reserved&&cap>=16&&arrayBoxCapacity(xs)==cap&&len(xs)==n,values:[first.value,last.value,withDefault,reverseDefault,any.value,final.value,absent.value,missing.value,fallback,reverseFallback,arrayBoxRead(xs,0).value,arrayBoxRead(xs,1).value,arrayBoxRead(xs,2).value,arrayBoxRead(xs,3).value,arrayBoxRead(xs,4).value]};
}
`))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

func ownedArrayFindAliases(files map[string]string) map[string]string {
	r := strings.NewReplacer("arrayBoxFind(", "find(", "arrayBoxFindLast(", "findLast(", "arrayBoxFindOr(", "findOr(", "arrayBoxFindLastOr(", "findLastOr(")
	out := map[string]string{}
	for name, source := range files {
		out[name] = r.Replace(source)
	}
	return out
}

// Independent Go searches copy ordinary values, using separate forward/reverse
// loops. NaNs stay unequal under the source predicate; value tokens retain bits.
func ownedArrayFindOracle(f collectionFixture, in ownedArrayCrossInput, n int) ([]bool, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	original := []collectionValue{x[0], x[1], y[2], x[3], x[4]}
	first, last := zero, zero
	firstOK, lastOK := false, false
	for i, v := range original[:n] {
		if v.value == y[2].value && int64(i) >= in.a && int64(i) < in.b {
			first = v
			firstOK = true
			break
		}
	}
	for i := n; i > 0; {
		i--
		v := original[i]
		if v.value == y[2].value && int64(i) >= in.a && int64(i) < in.b {
			last = v
			lastOK = true
			break
		}
	}
	withDefault, reverseDefault := first, last
	if !firstOK {
		withDefault = x[0]
	}
	if !lastOK {
		reverseDefault = x[4]
	}
	any, final := zero, zero
	if n > 0 {
		any = original[0]
		final = original[n-1]
	}
	values := []collectionValue{first, last, withDefault, reverseDefault, any, final, zero, zero, x[0], x[4]}
	for i := range original {
		v := zero
		if i < n {
			v = original[i]
		}
		values = append(values, v)
	}
	return []bool{firstOK, lastOK, n > 0, n > 0, false, false}, values
}
