package cppfrontendtest

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func collectionMethodFiles() map[string]string {
	var source strings.Builder
	var imports []string
	for _, b := range optionalKnownBindings() {
		imports = append(imports, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(imports, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	for _, f := range collectionFixtures() {
		key := "uint64(v)"
		switch f.name {
		case "string":
			key = "uint64(len(v))"
		case "boolean":
			key = "v?uint64(1):uint64(0)"
		case "float32":
			key = "uint64(bitCast<uint32>(v))"
		case "float64":
			key = "bitCast<uint64>(v)"
		}
		fmt.Fprintf(&source, `function Key%s(v:%s):uint64{return %s;}function Compare%s(a:%s,b:%s):int64{return Key%s(a)<Key%s(b)?-1:Key%s(a)>Key%s(b)?1:0;}`, f.name, f.name, key, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`function Run$T(x:uint64,y:uint64):void{
const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b,b];const fixed:[3]$T=[a,b,b];const empty:Array<$T>=[];
for(const v of xs.map((v:$T,i:int64):$T=>i==0?b:v)){Trace$T(v);}
for(const v of fixed["map"]((v:$T):$T=>v)){Trace$T(v);}
for(const v of xs.filter((v:$T,i:int64):boolean=>i!=1)){Trace$T(v);}
for(const v of fixed.filter((v:$T,i:int64):boolean=>i!=1)){Trace$T(v);}
for(const v of xs.toReversed()){Trace$T(v);}for(const v of fixed.toReversed()){Trace$T(v);}
for(const v of xs.toSorted(Compare$T)){Trace$T(v);}for(const v of fixed.toSortedBy(Key$T)){Trace$T(v);}
for(const v of xs.slice(-2)){Trace$T(v);}for(const v of fixed.slice(1,3)){Trace$T(v);}
for(const v of xs.concat([b],fixed)){Trace$T(v);}for(const v of fixed.concat([a])){Trace$T(v);}
for(const v of xs.toSpliced(1,1,a,b)){Trace$T(v);}for(const v of fixed.toSpliced(1,1,a)){Trace$T(v);}
for(const v of fixed.withElement(1,a)){Trace$T(v);}
for(const v of xs.reduce((acc:Array<$T>,v:$T):Array<$T>=>append(acc,v),empty)){Trace$T(v);}
for(const v of fixed.reduceRight((acc:Array<$T>,v:$T):Array<$T>=>append(acc,v),empty)){Trace$T(v);}
for(const v of xs.flatMap((v:$T):[2]$T=>[v,v])){Trace$T(v);}
const rows:[2][2]$T=[[a,b],[b,a]];for(const v of rows.flat()){Trace$T(v);}
const found=xs.find((v:$T,i:int64):boolean=>i==1);Traceuint64(found.ok?uint64(1):uint64(0));Trace$T(found.value);
const last=fixed.findLast((v:$T,i:int64):boolean=>i>=1);Traceuint64(last.ok?uint64(1):uint64(0));Trace$T(last.value);
Trace$T(xs.findOr((v:$T):boolean=>false,a));Trace$T(fixed.findLastOr((v:$T):boolean=>false,b));
Traceuint64(xs.every((v:$T,i:int64):boolean=>i<3)?uint64(1):uint64(0));Traceuint64(fixed.some((v:$T,i:int64):boolean=>i==1)?uint64(1):uint64(0));
Traceint64(xs.findIndex((v:$T,i:int64):boolean=>i==1));Traceint64(fixed.findLastIndex((v:$T,i:int64):boolean=>i>=1));Traceint64(xs.countIf((v:$T,i:int64):boolean=>i!=1));
xs.forEach((v:$T):void=>Trace$T(v));
Traceuint64(xs.includes(a)?uint64(1):uint64(0));Traceint64(fixed.indexOf(b));Traceint64(xs.lastIndexOf(b));
Traceuint64(empty.every((v:$T):boolean=>false)?uint64(1):uint64(0));Traceuint64(empty.some((v:$T):boolean=>true)?uint64(1):uint64(0));
let changed=xs.toReversed();changed=arrayWrite(changed,0,a).value;for(const v of xs){Trace$T(v);}for(const v of changed){Trace$T(v);}
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

func collectionMethodObserved(a, b collectionValue, _ uint64) []collectionValue {
	var out []collectionValue
	trace := func(v ...collectionValue) { out = append(out, v...) }
	xs := []collectionValue{a, b, b}
	clone := func(v []collectionValue) []collectionValue { return append([]collectionValue{}, v...) }
	mapValues := func(v []collectionValue, f func(collectionValue, int) collectionValue) []collectionValue {
		var r []collectionValue
		for i, n := range v {
			r = append(r, f(n, i))
		}
		return r
	}
	filter := func(v []collectionValue) []collectionValue {
		var r []collectionValue
		for i, n := range v {
			if i != 1 {
				r = append(r, n)
			}
		}
		return r
	}
	trace(mapValues(xs, func(v collectionValue, i int) collectionValue {
		if i == 0 {
			return b
		}
		return v
	})...)
	trace(clone(xs)...)
	trace(filter(xs)...)
	trace(filter(xs)...)
	reverse := func(v []collectionValue) []collectionValue {
		r := clone(v)
		for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
			r[i], r[j] = r[j], r[i]
		}
		return r
	}
	trace(reverse(xs)...)
	trace(reverse(xs)...)
	key := func(v collectionValue) uint64 {
		if s, ok := v.value.(string); ok {
			return uint64(len(s))
		}
		n, err := strconv.ParseUint(v.token, 10, 64)
		if err != nil {
			panic(err)
		}
		return n
	}
	sorted := clone(xs)
	sort.SliceStable(sorted, func(i, j int) bool { return key(sorted[i]) < key(sorted[j]) })
	trace(sorted...)
	trace(sorted...)
	trace(xs[1:]...)
	trace(xs[1:]...)
	joined := append(clone(xs), b)
	joined = append(joined, xs...)
	trace(joined...)
	trace(append(clone(xs), a)...)
	splice := append([]collectionValue{a, a, b}, xs[2:]...)
	trace(splice...)
	trace(a, a, b)
	trace(a, a, b)
	trace(clone(xs)...)
	trace(reverse(xs)...)
	for _, v := range xs {
		trace(v, v)
	}
	trace(a, b, b, a)
	trace(collectionToken(true), b, collectionToken(true), b, a, b)
	trace(collectionToken(true), collectionToken(true), collectionToken(int64(1)), collectionToken(int64(2)), collectionToken(int64(2)))
	trace(xs...)
	equal := func(x, y collectionValue) bool { return x.value == y.value }
	index, last := int64(-1), int64(-1)
	for i, v := range xs {
		if equal(v, b) {
			if index < 0 {
				index = int64(i)
			}
			last = int64(i)
		}
	}
	has := false
	for _, v := range xs {
		has = has || equal(v, a)
	}
	trace(collectionToken(has), collectionToken(index), collectionToken(last), collectionToken(true), collectionToken(false))
	changed := reverse(xs)
	changed[0] = a
	trace(xs...)
	trace(changed...)
	return out
}
