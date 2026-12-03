package cppfrontendtest

import (
	"reflect"
	"strconv"
	"strings"
)

func ownedArrayCloneFiles(methods bool) map[string]string {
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
function Clone$T(xs:Array<Box<$T>>):Array<Box<$T>>{return arrayBoxClone(xs);}
function Range$T(xs:Array<Box<$T>>,a:int64,b:int64):Array<Box<$T>>{return arrayBoxCloneRange(xs,a,b);}
function Values$T(xs:Array<Box<$T>>):Array<$T>{return arrayBoxToValues(xs);}
function Clones$T(x:uint64,y:uint64,n:int64,a:int64,b:int64,c:int64):{counts:[4]int64;flags:boolean;values:[20]$T}{
 const needle:$T=$V2;const initial:Array<Box<$T>>=[box($V0),box($V1),box(needle),box($V3),box($V4)];let xs=slice(initial,0,n);const cap=arrayBoxCapacity(xs);
 let copied=Clone$T(xs);let ranged=Range$T(xs,a,b);const values=Values$T(xs);const copyWrite=arrayBoxWrite(copied,0,needle);const rangeWrite=arrayBoxWrite(ranged,0,needle);const sourceWrite=arrayBoxWrite(xs,0,needle);
 return {counts:[len(xs),len(copied),len(ranged),len(values)],flags:arrayBoxCapacity(xs)==cap&&copyWrite==(n>0)&&sourceWrite==(n>0)&&rangeWrite==(len(ranged)>0),values:[xs.read(0).value,xs.read(1).value,xs.read(2).value,xs.read(3).value,xs.read(4).value,copied.read(0).value,copied.read(1).value,copied.read(2).value,copied.read(3).value,copied.read(4).value,ranged.read(0).value,ranged.read(1).value,ranged.read(2).value,ranged.read(3).value,ranged.read(4).value,values.read(0).value,values.read(1).value,values.read(2).value,values.read(3).value,values.read(4).value]};
}
`
		if methods {
			body = strings.NewReplacer("arrayBoxClone(xs)", "xs.clone()", "arrayBoxCloneRange(xs,a,b)", "xs.cloneRange(a,b)", "arrayBoxToValues(xs)", "xs.toValues()").Replace(body)
		}
		source.WriteString(strings.NewReplacer(r...).Replace(body))
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Ordinary Go slices provide independent value copies, with explicit bounds
// normalization and mutations after copying to expose unintended sharing.
func ownedArrayCloneOracle(f collectionFixture, in ownedArrayRangeInput, n int) ([]int, []collectionValue) {
	x, y := f.values(in.x), f.values(in.y)
	xs := append([]collectionValue(nil), []collectionValue{x[0], x[1], y[2], x[3], x[4]}[:n]...)
	copied := append([]collectionValue(nil), xs...)
	values := append([]collectionValue(nil), xs...)
	offset := func(v int64) int {
		if v < 0 {
			if v < -int64(n) {
				return 0
			}
			return n + int(v)
		}
		if v > int64(n) {
			return n
		}
		return int(v)
	}
	a, b := offset(in.a), offset(in.b)
	var ranged []collectionValue
	if a < b {
		ranged = append(ranged, xs[a:b]...)
	}
	for _, s := range [][]collectionValue{copied, ranged, xs} {
		if len(s) > 0 {
			s[0] = y[2]
		}
	}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(x[0].value)).Interface())
	var result []collectionValue
	for _, s := range [][]collectionValue{xs, copied, ranged, values} {
		for i := 0; i < 5; i++ {
			v := zero
			if i < len(s) {
				v = s[i]
			}
			result = append(result, v)
		}
	}
	return []int{n, len(copied), len(ranged), len(values)}, result
}
