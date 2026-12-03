package cppfrontendtest

import (
	"fmt"
	"strings"
)

func savedRestMethodFiles() map[string]string {
	core := `export function Gather<T>(this:Array<T>,head:T,...xs:Array<T>):Array<T>{return [...this,head,...xs];}
function First<T>(this:Array<T>,head:T=arrayRead(this,0).value,...xs:Array<T>):Array<T>{return [...this,head,...xs];}
export {First};export default Gather;
export function Echo<T>(this:T,...xs:Array<T>):Array<T>{return [this,...xs];}`
	var source strings.Builder
	var imports []string
	for _, b := range optionalKnownBindings() {
		imports = append(imports, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(imports, ","))
	source.WriteString(`import Merge,{Echo as Repeat,First} from "./api.kirsrc";
function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}
function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}
class Worker{base:uint64;Pack<T extends comparable>(head:T,...xs:Array<T>):Array<T>{Traceuint64(this.base);return [head,...xs];}}
`)
	for _, f := range collectionFixtures() {
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(replace.Replace(`function Run$T(x:uint64,y:uint64):void{
const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b];
let original=xs;const merge=original.Merge;const alias=merge;const first=original.First;
original=arrayWrite(original,0,b).value;
const joined=alias(b,a,...xs,b,...[]);for(const v of joined){Trace$T(v);}
const echo=a.Repeat;for(const v of echo(b,...xs)){Trace$T(v);}
for(const v of first()){Trace$T(v);}
for(const v of echo()){Trace$T(v);}
for(const v of (alias)(a,...xs)){Trace$T(v);}
const nested=():Array<$T>=>{const again=alias;return again(b,...xs);};for(const v of nested()){Trace$T(v);}
const explicit=b.Repeat<$T>;for(const v of explicit(a)){Trace$T(v);}
let worker=new Worker(x);const pack=worker.Pack<$T>;const copy=pack;worker.base=y;
for(const v of copy(a,...xs)){Trace$T(v);}
Trace$T(arrayRead(xs,0).value);Trace$T(arrayRead(original,0).value);
const empty:Array<$T>=[];const emptyMerge=empty.Merge;Traceuint64(uint64(len(emptyMerge(a))));
const rows:Array<Array<$T>>=[xs,[]];const adapted=map(rows,(items:Array<$T>):Array<$T>=>echo(...items));
for(const row of adapted){for(const v of row){Trace$T(v);}}
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"core.kirsrc": core, "api.kirsrc": `export {default,Echo,First} from "./core.kirsrc";`, "main.kirsrc": source.String()}
}

func savedRestMethodObserved(a, b collectionValue, x uint64) []collectionValue {
	var out []collectionValue
	trace := func(values ...collectionValue) { out = append(out, values...) }
	xs := []collectionValue{a, b}
	original := append([]collectionValue{}, xs...)
	snapshot := append([]collectionValue{}, original...)
	merge := func(head collectionValue, values ...collectionValue) []collectionValue {
		return append(append(append([]collectionValue{}, snapshot...), head), values...)
	}
	alias := merge
	first := func() []collectionValue { return merge(snapshot[0]) }
	original[0] = b
	trace(alias(b, a, a, b, b)...)
	echo := func(values ...collectionValue) []collectionValue { return append([]collectionValue{a}, values...) }
	trace(echo(b, a, b)...)
	trace(first()...)
	trace(echo()...)
	trace(alias(a, xs...)...)
	nested := func() []collectionValue { again := alias; return again(b, xs...) }
	trace(nested()...)
	explicit := func(values ...collectionValue) []collectionValue { return append([]collectionValue{b}, values...) }
	trace(explicit(a)...)
	base := x
	pack := func(head collectionValue, values ...collectionValue) []collectionValue {
		trace(collectionToken(base))
		return append([]collectionValue{head}, values...)
	}
	copy := pack
	trace(copy(a, xs...)...)
	trace(xs[0], original[0])
	emptyMerge := func(head collectionValue, values ...collectionValue) []collectionValue {
		return append([]collectionValue{head}, values...)
	}
	trace(collectionToken(uint64(len(emptyMerge(a)))))
	for _, items := range [][]collectionValue{xs, {}} {
		adapter := func(values []collectionValue) []collectionValue { return echo(values...) }
		trace(adapter(items)...)
	}
	return out
}
