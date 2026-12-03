package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayValueAccessFiles(methods bool) map[string]string {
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
		body := `
function Access$T(x:uint64,y:uint64,n:int64,a:int64,b:int64):{results:[9]int64;oks:[4]boolean;flags:boolean;values:[9]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 const initial:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];let prepared=slice(initial,0,n);
 const reserved=arrayBoxReserve(prepared,16);const cap=arrayBoxCapacity(prepared);const xs=prepared;
 const f=arrayBoxIndexOf(xs,vb);const l=arrayBoxLastIndexOf(xs,vb);const h=arrayBoxIncludes(xs,vb);
 const fa=arrayBoxIndexOf(xs,vb,a);const la=arrayBoxLastIndexOf(xs,vb,a);const ha=arrayBoxIncludes(xs,vb,a);
 const fb=arrayBoxIndexOf(xs,vb,b);const lb=arrayBoxLastIndexOf(xs,vb,b);const hb=arrayBoxIncludes(xs,vb,b);
 const aa=arrayBoxAt(xs,a);const ab=arrayBoxAt(xs,b);const last=arrayBoxAt(xs,-1);const huge=arrayBoxAt(xs,uint64(18446744073709551615));
 return {results:[f,l,h?1:0,fa,la,ha?1:0,fb,lb,hb?1:0],oks:[aa.ok,ab.ok,last.ok,huge.ok],flags:reserved&&cap>=16&&arrayBoxCapacity(xs)==cap&&len(xs)==n,values:[aa.value,ab.value,last.value,huge.value,arrayBoxRead(xs,0).value,arrayBoxRead(xs,1).value,arrayBoxRead(xs,2).value,arrayBoxRead(xs,3).value,arrayBoxRead(xs,4).value]};
}
`
		if methods {
			body = strings.NewReplacer("arrayBoxIndexOf(xs,", "xs.indexOf(", "arrayBoxLastIndexOf(xs,", "xs.lastIndexOf(", "arrayBoxIncludes(xs,", "xs.includes(", "arrayBoxAt(xs,", "xs.at(").Replace(body)
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Independent Go searches compare ordinary values, normalize a bounded slice
// position before traversal and use separate loops for first/last matches.
func ownedArrayValueAccessOracle(f collectionFixture, in ownedArrayCrossInput, n int) ([]int, []bool, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	original := []collectionValue{x[0], x[1], y[2], x[3], x[4]}
	xs := original[:n]
	search := func(start int64, reverse bool) int {
		if start < 0 {
			if start < -int64(n) {
				if reverse {
					return -1
				}
				start = 0
			} else {
				start += int64(n)
			}
		}
		if reverse {
			if start >= int64(n) {
				start = int64(n) - 1
			}
			for i := start; i >= 0; i-- {
				if xs[i].value == y[2].value {
					return int(i)
				}
			}
		} else {
			for i := start; i < int64(n); i++ {
				if xs[i].value == y[2].value {
					return int(i)
				}
			}
		}
		return -1
	}
	var results []int
	for _, p := range []struct{ forward, reverse int64 }{{0, int64(n) - 1}, {in.a, in.a}, {in.b, in.b}} {
		first, last := search(p.forward, false), search(p.reverse, true)
		has := 0
		if first >= 0 {
			has = 1
		}
		results = append(results, first, last, has)
	}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	var oks []bool
	var values []collectionValue
	for _, index := range []int64{in.a, in.b, -1} {
		if index < 0 {
			if index < -int64(n) {
				index = -1
			} else {
				index += int64(n)
			}
		}
		ok := index >= 0 && index < int64(n)
		v := zero
		if ok {
			v = xs[index]
		}
		oks = append(oks, ok)
		values = append(values, v)
	}
	oks = append(oks, false)
	values = append(values, zero)
	for i := range original {
		v := zero
		if i < n {
			v = original[i]
		}
		values = append(values, v)
	}
	return results, oks, values
}
