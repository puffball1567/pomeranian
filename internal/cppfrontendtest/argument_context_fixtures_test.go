package cppfrontendtest

import (
	"fmt"
	"strings"
)

const argumentContextHelpers = `
export function Identity<V>(value:V):V{return value;}
export function Choose<T extends comparable>(seed:T,value:T):T{return value;}
export function Vector<T extends comparable>(seed:T,values:Array<T>):Array<T>{return values;}
export function Pair<T extends comparable>(seed:T,values:[2]T):[2]T{return values;}
export function Row<T extends comparable>(seed:T,value:{value:T,pair:[2]T}):{value:T,pair:[2]T}{return value;}
export function Apply<T extends comparable>(value:T,callback:(value:T)=>T):T{return callback(value);}
export function Keep<T extends comparable>(seed:T,callback:(value:T)=>T):(value:T)=>T{return callback;}
export function Fallback<T extends comparable>(seed:T,callback:(value:T)=>T):T{return (callback??Identity<T>)(seed);}
export function Forward<U extends comparable>(value:U):U{return Apply(value,Identity);}
export function BuildForward<U extends comparable>(value:U):Array<U>{return Vector(value,[value]);}
export function Collect<T extends comparable>(seed:T,...values:Array<T>):Array<T>{return values;}
export function Mixed<T extends comparable,U>(seed:T,values:Array<T>,tag:U):Array<T>{return values;}
export function Prefix<T,TT extends comparable>(seed:TT,values:Array<TT>,tag:T):Array<TT>{return values;}
export function Default<T extends comparable=string>(seed:T,value:T):T{return value;}
`

var argumentContextArrays = []string{"empty", "values", "mixed", "prefix", "explicit", "spread", "rest", "emptyRest", "changed", "forward"}

func argumentContextFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,flag:boolean):{`, f.name)
		for _, name := range argumentContextArrays {
			fmt.Fprintf(&s, "%s:Array<%s>,", name, f.name)
		}
		fmt.Fprintf(&s, `scalars:[9]%s,pair:[2]%s}{const a:%s=%s;const b:%s=%s;const empty=API.Vector(a,[]);const values=API.Vector(a,[a,b]);const mixed=API.Mixed(a,[a,b],flag);const prefix=API.Prefix(a,[%s,b],flag);const explicit=API.Vector<%s>(a,[b,a]);const spread=API.Vector(a,[...empty,a,b]);const rest=API.Collect(a,%s,a,b);const emptyRest=API.Collect(a);let changed=API.Vector(a,[a,b]);changed=arrayWrite(changed,0,b).value;const pair=API.Pair(a,[%s,b]);const row=API.Row(a,{value:b,pair:[a,%s]});const kept=API.Keep(a,API.Identity);const chosen=API.Keep(a,flag?API.Identity:null)??API.Identity<%s>;return {empty:empty,values:values,mixed:mixed,prefix:prefix,explicit:explicit,spread:spread,rest:rest,emptyRest:emptyRest,changed:changed,forward:API.BuildForward(a),scalars:[API.Choose(a,%s),API.Apply(a,API.Identity),kept(b),API.Forward(a),API.Fallback(a,null),API.Default(a,b),row.value,row.pair[0],row.pair[1]],pair:[pair[0],chosen(pair[1])]};}`, f.name, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.items[1], f.name, f.items[1], f.items[1], f.items[1], f.name, f.items[1])
	}
	s.WriteString(`function Infer<T=uint8>(value:T):T{return value;}function result():int64{return Infer(300)-258;}`)
	return map[string]string{"core.kirsrc": argumentContextHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
