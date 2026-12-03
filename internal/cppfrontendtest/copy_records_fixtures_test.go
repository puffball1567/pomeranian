package cppfrontendtest

import (
	"fmt"
	"strings"
)

const copyRecordPacket = `{items:Array<T>,run:(value:T)=>T,value:T}`
const copyRecordTemplate = `
export function Identity<V>(value:V):V{return value;}
export function Make<T extends comparable>(a:T,items:Array<T>,callback:(value:T)=>T):$P{return {items:items,run:callback,value:a};}
export function Empty<T extends comparable>(value:T):$P{return {items:[],run:null,value:value};}
export function Copy<T extends comparable>(value:$P):$P{return value;}
export function AnyCopy<T extends comparable>(value:$P):$P{return Identity(value);}
export function Reference<T extends comparable>(value:$P):$P{const copy=Identity<$P>;return copy(value);}
export function Contextual<T extends comparable>(value:$P):$P{const copy:(value:$P)=>$P=Identity;return copy(value);}
export function Change<T extends comparable>(value:$P,replacement:T):$P{let local=value;local.items=arrayWrite(local.items,0,replacement).value;local.value=replacement;local.run=Identity<T>;return local;}
export function Project<T extends comparable>(value:$P):T{return (value.run??Identity<T>)(value.value);}
export function Has<T extends comparable>(value:$P):boolean{return value.run!=null;}
export function Nested<T extends comparable>(value:$P):{outer:$P,pair:[2]$P}{return {outer:value,pair:[value,value]};}
export function Fixed<T extends comparable>(value:$P):[2]$P{return [value,value];}
export function Default<T extends comparable,R=$P>(seed:T,value:R):R{return value;}
export function Zero<T extends comparable,R=$P>(seed:T):[0]R{return [];}
export function Loop<T extends comparable>(value:$P,n:uint32):$P{let local=value;for(let i:uint32=0;i<n;i++){local=Reference(local);}return local;}
export function Step<T extends comparable>(value:$P,element:T):$P{let local=value;local.items=append(local.items,element);local.value=element;return local;}
export function Fold<T extends comparable>(value:$P,values:Array<T>):$P{return reduce(values,Step<T>,value);}
export function Callback<T extends comparable>(value:$P,callback:(value:$P)=>$P):$P{return callback(value);}
export function Observe<T extends comparable>(a:T,b:T,n:uint32,flag:boolean,callback:(value:T)=>T):{packets:[14]$P,projected:[14]T,present:[14]boolean}{
 const packet=Make(a,[a,b],flag?callback:Identity<T>);
 const copied=Copy(packet);const any=AnyCopy(packet);const reference=Reference(packet);const contextual=Contextual(packet);const changed=Change(reference,b);const nested=Nested(packet);const fixed=Fixed(packet);const defaulted=Default<T>(a,packet);const defaults=[...Zero<T>(a),packet];const loop=Loop(packet,n);const folded=Fold(packet,[b,a]);const empty=Empty(a);
 const packets=[packet,copied,any,reference,contextual,changed,nested.outer,nested.pair[1],fixed[1],defaulted,defaults[0],Callback(loop,Identity),folded,empty];
 return {packets:packets,projected:map(packets,Project<T>),present:map(packets,Has<T>)};
}
`

func copyRecordHelpers() string {
	return strings.ReplaceAll(copyRecordTemplate, "$P", copyRecordPacket)
}
func copyRecordFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		packet := strings.ReplaceAll(copyRecordPacket, "T", f.name)
		fmt.Fprintf(&s, `function Unit%s(value:%s):%s{return %s;}function Run%s(x:uint64,y:uint64,n:uint32,flag:boolean):{packets:[14]%s,projected:[14]%s,present:[14]boolean}{const a:%s=%s;const b:%s=%s;return API.Observe(a,b,n,flag,Unit%s);}`, f.name, f.name, f.name, f.items[1], f.name, packet, f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.name)
	}
	s.WriteString(`function result():int64{return API.Project(API.Make(42,[],API.Identity));}`)
	return map[string]string{"core.kirsrc": copyRecordHelpers(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
