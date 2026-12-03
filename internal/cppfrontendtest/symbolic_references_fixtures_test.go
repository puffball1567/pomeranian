package cppfrontendtest

import (
	"fmt"
	"strings"
)

const symbolicReferenceHelpers = `
export function Identity<V>(value:V):V{return value;}
export function First<T extends comparable>(a:T,b:T):T{return a;}
export function Second<T extends comparable>(a:T,b:T):T{return b;}
export function Keep<T extends comparable>(callback:(value:T)=>T):(value:T)=>T{return callback;}
export function Default<T extends comparable,F=(value:T)=>T>(seed:T,callback:F):F{return callback;}
export function Empty<T extends comparable,F=(value:T)=>T>():[0]F{return [];}
export function Same<T extends comparable,U extends comparable=T>(a:T,b:U):U{return b;}
export function Explicit<T extends comparable>():(value:T)=>T{return Identity<T>;}
export function Contextual<T extends comparable>():(value:T)=>T{return Identity;}
export function Add<T extends integer>(a:T,b:T):T{return a+b;}
export function Subtract<T extends integer>(a:T,b:T):T{return a-b;}
export function Numbers<T extends integer>(a:T,b:T,flag:boolean):[4]T{const add=Add<T>;const sub:(a:T,b:T)=>T=Subtract;const selected=flag?Add<T>:Subtract<T>;return [add(a,b),sub(a,b),selected(a,b),add(sub(a,b),b)];}
export function Signed<T extends signedInteger>(a:T,b:T,flag:boolean):[4]T{const runner=Numbers<T>;return runner(a,b,flag);}
export function Unsigned<T extends unsignedInteger>(a:T,b:T,flag:boolean):[4]T{const runner=Numbers<T>;return runner(a,b,flag);}
export function Run<T extends comparable>(a:T,b:T,flag:boolean):[24]T{
 const id=Identity<T>;const contextual:(value:T)=>T=Identity;
 const second=Second<T>;const keep=Keep<T>;
 const inferredKeep:(callback:(value:T)=>T)=>(value:T)=>T=Keep;
 const cell=Identity<{v:T}>;const pair=Identity<[2]T>;
 const original=[a,b];const copied=pair(original);const mapped=map(original,Identity<T>);
 const clone=Identity<Array<T>>;const vector=clone([a,b]);
 const def=Default<T>;const make=Explicit<T>;
 const nested=Identity<{rows:[2]T,inner:{v:T}}>;
 const wrapped=nested({rows:original,inner:{v:b}});
 const selected=flag?First<T>:Second<T>;
 const callbacks=[...Empty<T>(),Identity<T>];
 const missing:(value:T)=>T=null;const fallback=missing??Identity<T>;
 const copy=Identity<(value:T)=>T>;const same=Same<T>;
 let changed=pair(original);changed[0]=b;
 return [id(a),contextual(b),Explicit<T>()(a),Contextual<T>()(b),second(a,b),keep(id)(a),inferredKeep(id)(b),cell({v:a}).v,copied[0],copied[1],mapped[0],mapped[1],arrayRead(vector,0).value,arrayRead(vector,1).value,def(a,id)(b),make()(a),wrapped.inner.v,selected(a,b),callbacks[0](a),fallback(b),copy(id)(a),same(a,b),changed[0],original[0]];
}
`

func symbolicReferenceFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for i, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,flag:boolean):[24]%s{const a:%s=%s;const b:%s=%s;return API.Run(a,b,flag);}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
		if i < 8 {
			kind := "Unsigned"
			if i < 4 {
				kind = "Signed"
			}
			fmt.Fprintf(&s, `function Numeric%s(x:uint64,y:uint64,flag:boolean):[4]%s{const a:%s=%s;const b:%s=%s;return API.%s(a,b,flag);}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), kind)
		}
	}
	s.WriteString(`function result():int64{return API.Explicit<int64>()(42);}`)
	return map[string]string{"core.kirsrc": symbolicReferenceHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
