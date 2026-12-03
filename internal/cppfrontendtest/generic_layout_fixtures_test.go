package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericLayoutHelpers = `
export function Layout<T extends number,U extends number>(a:T,b:U):[20]int64{
 staticAssert(sizeOf<T>()>0 && alignOf<T>()>0);
 staticAssert(offsetOf<{a:uint8,b:T,c:U}>(c)>=offsetOf<{a:uint8,b:T,c:U}>(b));
 return [sizeOf<T>(),alignOf<T>(),sizeOf<[3]T>(),alignOf<[3]T>(),
 sizeOf<{a:uint8,b:T,c:[2]U,d:boolean}>(),alignOf<{a:uint8,b:T,c:[2]U,d:boolean}>(),
 offsetOf<{a:uint8,b:T,c:[2]U,d:boolean}>(b),offsetOf<{a:uint8,b:T,c:[2]U,d:boolean}>(c),offsetOf<{a:uint8,b:T,c:[2]U,d:boolean}>(d),
 sizeOf<{head:uint8,inner:{a:T,b:U},tail:[2]T}>(),alignOf<{head:uint8,inner:{a:T,b:U},tail:[2]T}>(),
 offsetOf<{head:uint8,inner:{a:T,b:U},tail:[2]T}>(inner.a),offsetOf<{head:uint8,inner:{a:T,b:U},tail:[2]T}>(inner.b),offsetOf<{head:uint8,inner:{a:T,b:U},tail:[2]T}>(tail),
 sizeOf<[2]{a:T,b:U}>(),alignOf<[2]{a:T,b:U}>(),
 sizeOf<[0]T>()>0?1:0,alignOf<[0]T>()>0?1:0,sizeOf<{}>()>0?1:0,offsetOf<{a:T,b:U}>(b)];
}
export function Integer<T extends integer>(a:T):[20]int64{return Layout(a,a);}
export function Signed<T extends signedInteger>(a:T):[20]int64{return Integer(a);}
export function Unsigned<T extends unsignedInteger>(a:T):[20]int64{return Integer(a);}
export function Floating<T extends floating>(a:T):[20]int64{return Layout(a,a);}
export function Default<T extends number=int64>():int64{return sizeOf<T>();}
`

func genericLayoutFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for i, a := range numericConstraintFamilies() {
		for _, b := range numericConstraintFamilies() {
			fmt.Fprintf(&s, `function Run%s_%s(a:%s,b:%s):[20]int64{return API.Layout(a,b);}`, a.name, b.name, a.name, b.name)
		}
		helper := "Signed"
		if i >= 4 {
			helper = "Unsigned"
		}
		if i >= 8 {
			helper = "Floating"
		}
		fmt.Fprintf(&s, `function Specific%s(a:%s):[20]int64{return API.%s(a);}`, a.name, a.name, helper)
	}
	s.WriteString(`function Defaults():[3]int64{const inferred=API.Default;const callback:()=>int64=API.Default<float32>;return [API.Default(),inferred(),callback()];}function result():int64{return sizeOf<int64>()+34;}`)
	return map[string]string{"core.kirsrc": genericLayoutHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
