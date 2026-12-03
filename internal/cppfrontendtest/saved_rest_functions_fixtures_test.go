package cppfrontendtest

import (
	"fmt"
	"strings"
)

func savedRestFunctionFiles() map[string]string {
	var source strings.Builder
	var imports []string
	for _, b := range optionalKnownBindings() {
		imports = append(imports, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(imports, ","))
	source.WriteString(`import Default,{Collect,Dep} from "./api.kirsrc";import * as API from "./api.kirsrc";import {Gather as Other} from "./other.kirsrc";
function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}
class Utility{static Gather<T=string>(...xs:Array<T>):Array<T>{return xs;}static Head<T>(head:T,copy:T=head,...xs:Array<T>):Array<T>{return [head,copy,...xs];}}
`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`function Run$T(x:uint64,y:uint64):void{
const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b];
const collect=Collect<$T>;const alias=collect;
for(const v of alias(a,...xs,b,...[])){Trace$T(v);}
for(const v of (alias)(b,a)){Trace$T(v);}
const head=Default<$T>;for(const v of head(a)){Trace$T(v);}
for(const v of head(b,a,...xs)){Trace$T(v);}
type Local=Utility;const member=Local["Gather"]<$T>;const memberAlias=member;
for(const v of memberAlias(b,...xs)){Trace$T(v);}
const defaults=Local.Head<$T>;for(const v of (defaults)(b)){Trace$T(v);}
const namespaced=API.Collect<$T>;for(const v of namespaced(a,b)){Trace$T(v);}
const other=Other<$T>;for(const v of other(a,b)){Trace$T(v);}
const dependent=Dep<uint32,$T>;for(const v of dependent(a,...xs)){Trace$T(v);}
const nested=():Array<$T>=>{const again=alias;return again(b,...xs);};for(const v of nested()){Trace$T(v);}
const rows:Array<Array<$T>>=[xs,[]];const mapped=map(rows,(items:Array<$T>):Array<$T>=>member(...items));for(const row of mapped){for(const v of row){Trace$T(v);}}
let changed=alias(a,b);changed=arrayWrite(changed,0,b).value;for(const v of alias(a,b)){Trace$T(v);}for(const v of changed){Trace$T(v);}
Traceuint64(uint64(len(alias())));Traceuint64(uint64(len(member())));
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return map[string]string{
		"core.kirsrc":  `function Head<T>(head:T,copy:T=head,...xs:Array<T>):Array<T>{return [head,copy,...xs];}export {Head};export default Head;export function Gather<T=string>(...xs:Array<T>):Array<T>{return xs;}export function Dep<U extends integer=uint16,T=string>(...xs:Array<T>):Array<T>{const width=sizeOf<U>();return xs;}`,
		"other.kirsrc": `export function Gather<T=string>(...xs:Array<T>):Array<T>{return toReversed(xs);}`,
		"left.kirsrc":  `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`,
		"api.kirsrc":  `export * from "./left.kirsrc";export * from "./right.kirsrc";export {default,Gather as Collect} from "./core.kirsrc";`,
		"main.kirsrc": source.String(),
	}
}

func savedRestFunctionObserved(a, b collectionValue, _ uint64) []collectionValue {
	var out []collectionValue
	trace := func(v ...collectionValue) { out = append(out, v...) }
	xs := []collectionValue{a, b}
	collect := func(values ...collectionValue) []collectionValue { return append([]collectionValue{}, values...) }
	alias := collect
	trace(alias(a, a, b, b)...)
	trace(alias(b, a)...)
	head := func(v, copy collectionValue, values ...collectionValue) []collectionValue {
		return append([]collectionValue{v, copy}, values...)
	}
	trace(head(a, a)...)
	trace(head(b, a, xs...)...)
	member := func(values ...collectionValue) []collectionValue { return collect(values...) }
	memberAlias := member
	trace(memberAlias(b, a, b)...)
	defaults := head
	trace(defaults(b, b)...)
	namespaced := collect
	trace(namespaced(a, b)...)
	other := func(values ...collectionValue) []collectionValue {
		copy := collect(values...)
		for i, j := 0, len(copy)-1; i < j; i, j = i+1, j-1 {
			copy[i], copy[j] = copy[j], copy[i]
		}
		return copy
	}
	trace(other(a, b)...)
	dependent := collect
	trace(dependent(a, a, b)...)
	nested := func() []collectionValue { again := alias; return again(append([]collectionValue{b}, xs...)...) }
	trace(nested()...)
	for _, row := range [][]collectionValue{xs, {}} {
		adapter := func(items []collectionValue) []collectionValue { return member(items...) }
		trace(adapter(row)...)
	}
	changed := alias(a, b)
	changed[0] = b
	trace(alias(a, b)...)
	trace(changed...)
	trace(collectionToken(uint64(len(alias()))), collectionToken(uint64(len(member()))))
	return out
}
