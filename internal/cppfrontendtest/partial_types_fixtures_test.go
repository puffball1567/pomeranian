package cppfrontendtest

import (
	"fmt"
	"strings"
)

const partialTypesCore = `export function Pick<P,V>(head:P,value:V):V{return value;}
export function Values<P,V>(head:P,value:V,values:Array<V>):Array<V>{return values;}
export function Copy<P,V>(head:P,values:Array<V>):Array<V>{return values;}
export function Fixed<P,V>(head:P,values:[3]V):[3]V{return values;}
export function Gather<P,V>(head:P,...values:Array<V>):Array<V>{return values;}
export function Last<P,V>(value:V):V{return value;}
function Fallback<V extends comparable>(value:V):V{return value;}
export function Apply<P,V extends comparable>(head:P,values:Array<V>,fn:(value:V)=>V):Array<V>{return map(values,fn??Fallback<V>);}
export function Mixed<P,V,W=string>(head:P,value:V,result:W):W{return result;}
export function Default<P,V=uint8>(head:P,value:V):V{return value;}
export function Empty<P,V,W=string>(head:P,value:V):Array<W>{return [];}
export function Forward<V extends comparable>(value:V):V{return Pick<int8>(7,value);}
export const Arrow=<P,V>(head:P,value:V):V=>value;`

func partialTypesFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";
class Helper{base:int64;static StaticPick<P,V>(head:P,value:V):V{return value;}Pick<P,V>(head:P,value:V):V{return value;}}
`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		main.WriteString(r.Replace(`
function Run$T(x:uint64,y:uint64):{arrays:[6]Array<$T>;values:[8]$T;metrics:[2]int64}{
 const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b,a];const fixed:[3]$T=[a,b,a];const helper=new Helper(0);
 const selected:(head:int8,value:$T)=>$T=API.Pick<int8>;
 const bound:(head:int8,value:$T)=>$T=helper.Pick<int8>;
 const pair=API.Fixed<int8>(7,fixed);
 return {arrays:[API.Copy<int8>(7,xs),API.Gather<int8>(7,a,b,a),API.Gather<int8>(7,...fixed),API.Apply<int8>(7,xs,API.Last<int8>),API.Mixed<int8>(7,a,xs),API.Values<int8>(7,a,[a,b,a])],
 values:[API.Pick<int8>(7,a),selected(7,b),Helper.StaticPick<int8>(7,a),helper.Pick<int8>(7,b),bound(7,a),API.Arrow<int8>(7,b),API.Forward(a),pair[1]],
 metrics:[int64(API.Default<int8>(7,255)),len(API.Empty<int8>(7,a))]};
}`))
	}
	main.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"core.kirsrc": partialTypesCore, "left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`, "main.kirsrc": main.String()}
}

func partialTypesTypedArraySource() string {
	var s strings.Builder
	s.WriteString(`function Pack<P,V>(head:P,value:V,values:Array<V>):Array<V>{return values;}`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Keep%s(v:%s):Array<%s>{return Pack<int8>(7,v,[v]);}`, f.name, f.name, f.name)
	}
	s.WriteString(`function result():int64{return 42;}`)
	return s.String()
}
