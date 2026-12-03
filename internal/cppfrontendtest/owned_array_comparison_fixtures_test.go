package cppfrontendtest

import (
	"reflect"
	"strings"
)

func ownedArrayComparisonFiles(methods bool) map[string]string {
	var source strings.Builder
	for _, f := range ownedArrayFamilies() {
		r := []string{"$T", f.name}
		for i, item := range f.items {
			r = append(r, "$L"+string(rune('0'+i)), strings.ReplaceAll(item, "seed", "x"), "$R"+string(rune('0'+i)), strings.ReplaceAll(item, "seed", "y"))
		}
		body := `
function Same$T(a:Array<Box<$T>>,b:Array<Box<$T>>):boolean{return arrayBoxEqual(a,b);}
function Prefix$T(a:Array<Box<$T>>,b:Array<Box<$T>>):boolean{return arrayBoxStartsWith(a,b);}
function Suffix$T(a:Array<Box<$T>>,b:Array<Box<$T>>):boolean{return arrayBoxEndsWith(a,b);}
function Compare$T(x:uint64,y:uint64,n:int64,m:int64):{results:[12]boolean;flags:boolean;values:[10]$T}{
 const left:Array<Box<$T>>=[box($L0),box($L1),box($L2),box($L3),box($L4)];
 const right:Array<Box<$T>>=[box($R0),box($R1),box($R2),box($R3),box($R4)];
 let lp=slice(left,0,n);let rp=slice(right,0,m);const lr=arrayBoxReserve(lp,16);const rr=arrayBoxReserve(rp,16);const lc=arrayBoxCapacity(lp);const rc=arrayBoxCapacity(rp);const a=lp;const b=rp;const empty:Array<Box<$T>>=[];
 const eq=Same$T(a,b);const prefix=Prefix$T(a,b);const suffix=Suffix$T(a,b);
 const rev=Same$T(b,a);const rprefix=Prefix$T(b,a);const rsuffix=Suffix$T(b,a);
 const self=arrayBoxEqual(a,a);const otherSelf=arrayBoxEqual(b,b);
 return {results:[eq,prefix,suffix,rev,rprefix,rsuffix,self,otherSelf,arrayBoxStartsWith(a,empty),arrayBoxEndsWith(a,empty),arrayBoxEqual(empty,empty),arrayBoxStartsWith(empty,a)],flags:lr&&rr&&arrayBoxCapacity(a)==lc&&arrayBoxCapacity(b)==rc&&len(a)==n&&len(b)==m,values:[arrayBoxRead(a,0).value,arrayBoxRead(a,1).value,arrayBoxRead(a,2).value,arrayBoxRead(a,3).value,arrayBoxRead(a,4).value,arrayBoxRead(b,0).value,arrayBoxRead(b,1).value,arrayBoxRead(b,2).value,arrayBoxRead(b,3).value,arrayBoxRead(b,4).value]};
}
`
		if methods {
			body = strings.NewReplacer("arrayBoxEqual(a,b)", "a.sameValues(b)", "arrayBoxStartsWith(a,b)", "a.startsWith(b)", "arrayBoxEndsWith(a,b)", "a.endsWith(b)", "arrayBoxEqual(a,a)", "sameValues(a,a)", "arrayBoxEqual(b,b)", "b.sameValues(b)", "arrayBoxStartsWith(a,empty)", "startsWith(a,empty)", "arrayBoxEndsWith(a,empty)", "endsWith(a,empty)", "arrayBoxEqual(empty,empty)", "empty.sameValues(empty)", "arrayBoxStartsWith(empty,a)", "empty.startsWith(a)").Replace(body)
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Ordinary Go values provide the reference. Every observed payload is compared;
// self-comparison does not imply equality when an input contains a NaN.
func ownedArrayComparisonOracle(f collectionFixture, x, y uint64, n, m int) ([]bool, []collectionValue) {
	left, right := f.values(x), f.values(y)
	a, b := left[:n], right[:m]
	equal := func(a, b []collectionValue) bool {
		if len(a) != len(b) {
			return false
		}
		for i, v := range a {
			if v.value != b[i].value {
				return false
			}
		}
		return true
	}
	prefix := func(a, b []collectionValue) bool { return len(b) <= len(a) && equal(a[:len(b)], b) }
	suffix := func(a, b []collectionValue) bool { return len(b) <= len(a) && equal(a[len(a)-len(b):], b) }
	results := []bool{equal(a, b), prefix(a, b), suffix(a, b), equal(b, a), prefix(b, a), suffix(b, a), equal(a, a), equal(b, b), true, true, true, n == 0}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(left[0].value)).Interface())
	values := make([]collectionValue, 10)
	for i := 0; i < 5; i++ {
		values[i] = zero
		values[i+5] = zero
		if i < n {
			values[i] = left[i]
		}
		if i < m {
			values[i+5] = right[i]
		}
	}
	return results, values
}
