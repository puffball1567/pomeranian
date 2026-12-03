package cppfrontendtest

import (
	"fmt"
	"reflect"
	"strings"
)

func ownedArrayMapFiles() map[string]string {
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
		replace := strings.NewReplacer(r...)
		source.WriteString(replace.Replace(`
type Entry$T={index:int64;value:$T};
function Expand$T(xs:Array<Box<$T>>,seed:$T):Array<$T>{const extra=seed;return arrayBoxFlatMap(xs,(v:$T,i:int64):[2]$T=>[v,extra]);}
function Convert$T(x:uint64,y:uint64,n:int64):{lengths:[6]int64;indices:[15]int64;matches:[5]boolean;flags:boolean;values:[41]$T}{
 const va:$T=$A;const vz:$T=$Z;const vb:$T=$B;const vn:$T=$N;const vo:$T=$O;
 const initial:Array<Box<$T>>=[box(va),box(vz),box(vb),box(vn),box(vo)];
 let prepared=slice(initial,0,n);const reserved=arrayBoxReserve(prepared,16);const capacity=arrayBoxCapacity(prepared);const xs=prepared;
 const extra=vb;const target=vb;
 const identity=(v:$T):$T=>v;let mapped=arrayBoxMap(xs,identity);
 const entry=(v:$T,i:int64):Entry$T=>({index:i,value:v});const records=arrayBoxMap(xs,entry);
 const fixed=Expand$T(xs,extra);
 const chunks=arrayBoxFlatMap(xs,(v:$T,i:int64):Array<$T>=>i%2==0?[v,extra]:[]);
 const matches=arrayBoxMap(xs,(v:$T):boolean=>v==target);
 const pairs=arrayBoxFlatMap(xs,(v:$T,i:int64):[2]Entry$T=>[{index:i,value:v},{index:i+10,value:extra}]);
`))
		var snapshots []string
		for _, group := range []struct {
			name   string
			n      int
			record bool
		}{{"mapped", 5, false}, {"records", 5, true}, {"fixed", 10, false}, {"chunks", 6, false}, {"pairs", 10, true}} {
			for i := 0; i < group.n; i++ {
				expr := fmt.Sprintf("arrayRead(%s,%d).value", group.name, i)
				if group.record {
					expr += ".value"
				}
				snapshots = append(snapshots, expr)
			}
		}
		source.WriteString(replace.Replace(" const before:[36]$T=[" + strings.Join(snapshots, ",") + "];\n"))
		source.WriteString(" const changed=arrayWrite(mapped,0,extra);mapped=changed.value;\n return {lengths:[len(mapped),len(records),len(fixed),len(chunks),len(matches),len(pairs)],indices:[")
		var indices, matches, values []string
		for i := 0; i < 5; i++ {
			indices = append(indices, fmt.Sprintf("arrayRead(records,%d).value.index", i))
			matches = append(matches, fmt.Sprintf("arrayRead(matches,%d).value", i))
		}
		for i := 0; i < 10; i++ {
			indices = append(indices, fmt.Sprintf("arrayRead(pairs,%d).value.index", i))
		}
		for i := 0; i < 36; i++ {
			values = append(values, fmt.Sprintf("before[%d]", i))
		}
		for i := 0; i < 5; i++ {
			values = append(values, fmt.Sprintf("arrayBoxRead(xs,%d).value", i))
		}
		source.WriteString(strings.Join(indices, ",") + "],matches:[" + strings.Join(matches, ",") + "],flags:reserved&&capacity>=16&&arrayBoxCapacity(xs)==capacity&&len(xs)==n&&changed.ok==(n>0),values:[" + strings.Join(values, ",") + "]};}\n")
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// Ordinary Go map/flatMap loops build independent payload slices and indexed
// records. The owner-array emitter and move operations are not used by this model.
func ownedArrayMapOracle(f collectionFixture, x, y uint64, n int) ([]int, []int, []bool, []collectionValue) {
	a, b := f.values(x), f.values(y)
	original := []collectionValue{a[0], a[1], b[2], a[3], a[4]}
	xs := original[:n]
	mapped := append([]collectionValue(nil), xs...)
	records := append([]collectionValue(nil), xs...)
	var fixed, chunks, pairs []collectionValue
	var pairIndices []int
	var match []bool
	for i, v := range xs {
		fixed = append(fixed, v, b[2])
		if i%2 == 0 {
			chunks = append(chunks, v, b[2])
		}
		pairs = append(pairs, v, b[2])
		pairIndices = append(pairIndices, i, i+10)
		match = append(match, v.value == b[2].value)
	}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(a[0].value)).Interface())
	var values []collectionValue
	for _, group := range []struct {
		data []collectionValue
		n    int
	}{{mapped, 5}, {records, 5}, {fixed, 10}, {chunks, 6}, {pairs, 10}, {xs, 5}} {
		for i := 0; i < group.n; i++ {
			v := zero
			if i < len(group.data) {
				v = group.data[i]
			}
			values = append(values, v)
		}
	}
	indices := make([]int, 15)
	for i := 0; i < n; i++ {
		indices[i] = i
	}
	copy(indices[5:], pairIndices)
	matches := make([]bool, 5)
	copy(matches, match)
	return []int{n, n, len(fixed), len(chunks), n, len(pairs)}, indices, matches, values
}
