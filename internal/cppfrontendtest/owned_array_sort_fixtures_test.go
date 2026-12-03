package cppfrontendtest

import (
	"fmt"
	"reflect"
	"strings"
)

func ownedArraySortFiles() map[string]string {
	var out strings.Builder
	for _, f := range ownedArrayFamilies() {
		compare := "return a<b?-1:(a>b?1:0);"
		if f.name == "boolean" {
			compare = "return a==b?0:(a?1:-1);"
		}
		if f.name == "float32" || f.name == "float64" {
			compare = "if(isNaN(a)){return isNaN(b)?0:1;}if(isNaN(b)){return -1;}" + compare
		}
		fmt.Fprintf(&out, "function Compare%s(a:%s,b:%s):int8{%s}\n", f.name, f.name, f.name, compare)
		fmt.Fprintf(&out, "function Sort%s(xs:Array<Box<%s>>):int64{return arrayBoxSort(xs,Compare%s);}\n", f.name, f.name, f.name)
		for _, key := range dynamicSortKeyTypes {
			expr := key + "(basis+uint64(i)*uint64(17))"
			if key == "boolean" {
				expr = "(basis+uint64(i)*uint64(17))%uint64(3)==uint64(0)"
			}
			if key == "string" {
				expr = `formatInteger((basis+uint64(i)*uint64(17))%uint64(7))+suffix`
			}
			fmt.Fprintf(&out, "function Key%s%s(xs:Array<Box<%s>>,seed:uint64):int64{const basis=seed;const suffix=\"\\0🐱owned-key-012345678901234567890\";return arrayBoxSortBy(xs,(v:%s,i:int64):%s=>%s);}\n", f.name, key, f.name, f.name, key, expr)
		}
		fmt.Fprintf(&out, "function Run%s(x:uint64,y:uint64,n:int64):{counts:[11]int64;flags:boolean;values:[55]%s}{", f.name, f.name)
		var values []string
		for i := 0; i < 5; i++ {
			seed := "x"
			if i == 2 {
				seed = "y"
			}
			values = append(values, "box("+strings.ReplaceAll(f.items[i], "seed", seed)+")")
		}
		fmt.Fprintf(&out, "let xs:Array<Box<%s>>=[%s];xs=slice(xs,0,n);const reserved=arrayBoxReserve(xs,16);const capacity=arrayBoxCapacity(xs);", f.name, strings.Join(values, ","))
		var counts, observations []string
		for stage := 0; stage < 11; stage++ {
			call := "Sort" + f.name + "(xs)"
			if stage > 0 {
				call = "Key" + f.name + dynamicSortKeyTypes[stage-1] + "(xs,x)"
			}
			name := fmt.Sprintf("c%d", stage)
			counts = append(counts, name)
			fmt.Fprintf(&out, "const %s=%s;", name, call)
			for i := 0; i < 5; i++ {
				v := fmt.Sprintf("v%d_%d", stage, i)
				observations = append(observations, v)
				fmt.Fprintf(&out, "const %s=arrayBoxRead(xs,%d).value;", v, i)
			}
		}
		fmt.Fprintf(&out, "return {counts:[%s],flags:reserved&&arrayBoxCapacity(xs)==capacity&&len(xs)==n,values:[%s]};}\n", strings.Join(counts, ","), strings.Join(observations, ","))
	}
	out.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": out.String()}
}

// The reference uses Go's stable slice sorter on ordinary pointer payloads,
// independently of index-run merging and owner permutation in generated C++.
func ownedArraySortOracle(f collectionFixture, x, y uint64, n int) []collectionValue {
	a, b := f.values(x), f.values(y)
	values := []collectionValue{a[0], a[1], b[2], a[3], a[4]}
	values = values[:n]
	values = dynamicSortReference(values, func(_ int, v collectionValue) any { return v.value })
	zero := collectionToken(reflect.Zero(reflect.TypeOf(a[0].value)).Interface())
	var observations []collectionValue
	snapshot := func() {
		for i := 0; i < 5; i++ {
			v := zero
			if i < len(values) {
				v = values[i]
			}
			observations = append(observations, v)
		}
	}
	snapshot()
	for _, key := range dynamicSortKeyTypes {
		values = dynamicSortReference(values, func(i int, _ collectionValue) any { return dynamicSortKey(key, x, i) })
		snapshot()
	}
	return observations
}
