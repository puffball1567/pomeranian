package cppfrontendtest

import (
	"fmt"
	"strings"
)

const aggregateGenericHelpers = `
export function Copy<V extends comparable>(value:V):V{return value;}
export function Pair<V extends comparable>(value:V):[2]V{return [value,value];}
export function Same<V extends comparable>(a:V,b:V=a):boolean{return a==b;}
export function Choose<V extends comparable>(a:V,b:V,flag:boolean):V{return flag?a:b;}
export function Empty<T extends comparable,U extends comparable={value:T}>(seed:T):Array<U>{return [];}
export function Layers<T extends comparable,U extends comparable={value:T},V extends comparable={inner:U,pair:[2]T}>(seed:T):Array<V>{return [];}
export function Values<T extends comparable>(a:T,b:T,flag:boolean):{values:[16]T,flags:[4]boolean}{
 const packed={value:a,rows:[a,b]};const copied=Copy(packed);const paired=Pair(packed);
 const other={value:b,rows:[b,a]};const selected=Choose(packed,other,flag);let changed=Copy(selected);changed.rows[0]=b;changed.value=b;
 const nested=Copy({inner:packed,row:[packed,selected]});const forwarded=Copy([packed,other]);const empty:[0]T=[];
 return {values:[a,b,packed.value,copied.value,paired[0].value,paired[1].rows[1],selected.value,selected.rows[1],changed.value,changed.rows[0],packed.rows[0],selected.rows[0],nested.inner.value,nested.row[1].rows[1],forwarded[0].value,forwarded[1].value],flags:[Same(packed),Same(packed,{value:b,rows:[a,b]}),Same([packed,packed],[packed,packed]),Same(empty,empty)]};
}
export function Defaults<T extends comparable>(a:T,b:T):[6]T{
 const one=append(Empty(a),{value:a});const two=append(Layers(a),{inner:{value:b},pair:[a,b]});const saved=arrayRead(one,0).value;let changed=Copy(saved);changed.value=b;
 const partial=append(Empty<T>(a),{value:b});
 return [arrayRead(one,0).value.value,changed.value,arrayRead(two,0).value.inner.value,arrayRead(two,0).value.pair[0],arrayRead(two,0).value.pair[1],arrayRead(partial,0).value.value];
}
`

func aggregateGenericFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		a, b := strings.ReplaceAll(f.items[0], "seed", "x"), strings.ReplaceAll(f.items[0], "seed", "y")
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,flag:boolean):{values:[23]%s,flags:[4]boolean}{const a:%s=%s;const b:%s=%s;const generic=API.Values(a,b,flag);const defaults=API.Defaults(a,b);const callback=API.Empty<%s>;const fromCallback=arrayRead(append(callback(a),{value:b}),0).value.value;return {values:[...generic.values,...defaults,fromCallback],flags:generic.flags};}`, f.name, f.name, f.name, a, f.name, b, f.name)
	}
	s.WriteString(`function Legacy():int64{const xs=append(API.Empty<int64,boolean>(0),true);const callback=API.Empty<int64,{other:int64}>;const ys=append(callback(0),{other:42});return arrayRead(xs,0).value?arrayRead(ys,0).value.other:0;}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": aggregateGenericHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
