package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericCallbackHelpers = `
export function Identity<T extends comparable>(value:T):T{return value;}
export function Clone<V>(value:V):V{return value;}
export function Second<T extends comparable>(a:T,b:T):T{return b;}
export function Apply<T extends comparable,U extends comparable>(callback:(value:T)=>U,value:T):U{return callback(value);}
export function Twice<T extends comparable>(callback:(value:T)=>T,value:T):T{return callback(callback(value));}
export function Keep<T extends comparable>(callback:(value:T)=>T):(value:T)=>T{return callback;}
export function Select<T extends comparable>(first:(value:T)=>T,second:(value:T)=>T,flag:boolean):(value:T)=>T{return flag?first:second;}
export function Invoke<T extends comparable>(callback:(a:T,b:T)=>T,a:T,b:T):T{return callback(a,b);}
export function Rows<T extends comparable,U extends comparable>(callback:(value:T)=>U,values:[2]T):[2]U{return map(values,callback);}
export function Cells<T extends comparable>(callback:(value:{v:T})=>{v:T},value:T):T{return callback({v:value}).v;}
export function Nest<T extends comparable>(callback:(inner:(value:T)=>T)=>(value:T)=>T,inner:(value:T)=>T,value:T):T{return callback(inner)(value);}
export function Default<T extends comparable,F=(value:T)=>T>(seed:T,callback:F):F{return callback;}
export function Empty<T extends comparable,F=(value:T)=>T>(seed:T):[0]F{return [];}
export function EmptyNested<T extends comparable,G=(callback:(value:T)=>T)=>(value:T)=>T>(seed:T):[0]G{return [];}
export function Forward<T extends comparable>(callback:(value:T)=>T,value:T):T{const returned=Default<T>(value,callback);return returned(value);}
export function Buffer<T extends comparable>(callback:(values:Array<T>)=>Array<T>,a:T,b:T):Array<T>{return callback([a,b]);}
export function Maybe<T extends comparable>(callback:(value:T)=>T,value:T):void{callback?.(value);}
`

func genericCallbackFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Zero%s(value:%s):%s{return %s;}function Cell%s(value:{v:%s}):{v:%s}{return value;}`, f.name, f.name, f.name, f.items[1], f.name, f.name, f.name)
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,flag:boolean):[24]%s{const a:%s=%s;const b:%s=%s;`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
		fmt.Fprintf(&s, `const id=API.Identity<%s>;const second=API.Second<%s>;const zero=Zero%s;const cell=Cell%s;const keep=API.Keep<%s>;`, f.name, f.name, f.name, f.name, f.name)
		fmt.Fprintf(&s, `const original=[a,b];const mapped=API.Rows(id,original);const zeros=API.Rows(zero,original);let changed=API.Rows(id,original);changed[0]=b;const chosen=API.Select(id,zero,flag);const restored=(API.Default<%s>)(a,zero);const callbacks=[...API.Empty<%s>(a),id];const explicit=API.Default<%s,(a:%s,b:%s)=>%s>(a,second);const missing:(value:%s)=>%s=null;const fallback=API.Keep(missing)??id;API.Maybe(missing,a);const nested=[...API.EmptyNested<%s>(a),keep];const vector=API.Buffer(API.Clone<Array<%s>>,a,b);`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		s.WriteString(`return [API.Apply(id,a),API.Apply(zero,a),API.Twice(zero,a),API.Keep(id)(a),chosen(a),API.Invoke(second,a,b),mapped[0],mapped[1],zeros[0],zeros[1],API.Cells(cell,a),API.Nest(keep,zero,a),API.Forward(id,a),restored(a),callbacks[0](b),explicit(a,b),changed[0],original[0],original[1],mapped[0],fallback(a),nested[0](zero)(a),arrayRead(vector,0).value,arrayRead(vector,1).value];}`)
	}
	s.WriteString(`function result():int64{return API.Apply(API.Identity<int64>,42);}`)
	return map[string]string{"core.kirsrc": genericCallbackHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
