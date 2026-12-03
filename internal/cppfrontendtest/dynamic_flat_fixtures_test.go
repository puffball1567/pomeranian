package cppfrontendtest

import (
	"fmt"
	"strings"
)

const dynamicFlatResult = `{values:[16]Array<T>,packets:[2]Array<$P>,projects:[2]Array<T>,present:[2]Array<boolean>,callbackResult:T,callbackPresent:Array<boolean>}`
const dynamicFlatTemplate = `
const FLAT_DEPTH:uint8=uint8(3)+uint8(4);
export function FlatDD<T extends comparable>(rows:Array<Array<T>>):Array<T>{return flat(rows);}
export function FlatDF<T extends comparable>(rows:Array<[2]T>):Array<T>{return flat(rows);}
export function FlatFD<T extends comparable>(rows:[2]Array<T>):Array<T>{return flat(rows);}
export function FlatDeep<T extends comparable>(rows:Array<Array<Array<T>>>):Array<T>{return flat(rows,uint16(2));}
export function FlatMixed<T extends comparable>(rows:[2]Array<[1]Array<T>>):Array<T>{return flat(rows,1+2);}
export function FlatFixedFirst<T extends comparable>(rows:[2][1]Array<T>):Array<T>{return flat(rows,2);}
export function FlatPair<T extends comparable>(v:T):Array<T>{return [v,v];}
export function FlatOne<T extends comparable>(v:T):[1]T{return [v];}
export function FlatProjects<T extends comparable>(values:Array<$P>):Array<T>{return map(values,Project<T>);}
export function FlatPresence<T extends comparable>(values:Array<$P>):Array<boolean>{return map(values,Has<T>);}
export function FlatHas<T extends comparable>(callback:(v:T)=>T):boolean{return callback!=null;}
export function ObserveFlat<T extends comparable>(a:T,b:T,n:uint32,flag:boolean,callback:(value:T)=>T):$R{
 const rows:Array<Array<T>>=[[a,b],[],[b],[a]];const dd=FlatDD(rows);const changed=arrayWrite(dd,0,b).value;
 const fixedRows:Array<[2]T>=[[a,b],[b,a]];const df=FlatDF(fixedRows);
 const dynamicRows:[2]Array<T>=[[a,b],[b]];const fd=FlatFD(dynamicRows);
 const cube:Array<Array<Array<T>>>=[rows,[[],[a]]];const deep=FlatDeep(cube);
 const mixed:[2]Array<[1]Array<T>>=[[[[a,b]],[[]]],[[[b]],[[a]]]];const mixedFlat=FlatMixed(mixed);
 const fixedFirst:[2][1]Array<T>=[[[a,b]],[[b]]];const fixedFlat=FlatFixedFirst(fixedFirst);
 const empty:Array<Array<T>>=[];const zeros:Array<[0]T>=[[],[]];const zeroOuter:[0]Array<T>=[];
 const fixedMapped=flatMap([a,b],FlatPair<T>);const scalars:Array<T>=[a,b];const dynamicMapped=flatMap(scalars,FlatOne<T>);
 const selected=flat(flag?rows:toReversed(rows));let repeated:Array<T>=[];for(let i:uint32=0;i<n;i++){repeated=concat(repeated,flat(dynamicRows));}
 const values=[dd,changed,df,fd,deep,mixedFlat,fixedFlat,FlatSeven(a,b),flat(empty),flat(zeros),flat(zeroOuter),fixedMapped,dynamicMapped,selected,repeated,flat(slice(rows,1))];
 const packet=Make(a,[a,b],flag?callback:Identity<T>);const emptyPacket=Empty(b);
 const packetRows:Array<Array<$P>>=[[packet],[],[emptyPacket,packet]];const packetsFlat=flat(packetRows);
 const changedPacket=Change(arrayRead(packetsFlat,0).value,b);const packetValues=[packetsFlat,arrayWrite(packetsFlat,0,changedPacket).value];
 const callbackRows:Array<Array<(v:T)=>T>>=[[flag?callback:Identity<T>],[],[null,Identity<T>]];const callbacks=flat(callbackRows);
 return {values:values,packets:packetValues,projects:map(packetValues,FlatProjects<T>),present:map(packetValues,FlatPresence<T>),callbackResult:(arrayRead(callbacks,n).value??Identity<T>)(a),callbackPresent:map(callbacks,FlatHas<T>)};
}
`

func dynamicFlatHelpers() string {
	var deep strings.Builder
	deep.WriteString("export function FlatSeven<T extends comparable>(a:T,b:T):Array<T>{const row:Array<T>=[a,b];")
	prior := "row"
	for level := 1; level <= 7; level++ {
		name := fmt.Sprintf("level%d", level)
		typ := strings.Repeat("Array<", level+1) + "T" + strings.Repeat(">", level+1)
		fmt.Fprintf(&deep, "const %s:%s=[%s,[]];", name, typ, prior)
		prior = name
	}
	fmt.Fprintf(&deep, "return flat(%s,FLAT_DEPTH);}", prior)
	shape := strings.ReplaceAll(dynamicFlatResult, "$P", copyRecordPacket)
	return copyRecordHelpers() + strings.NewReplacer("$P", copyRecordPacket, "$R", shape).Replace(dynamicFlatTemplate) + deep.String()
}
func dynamicFlatFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	shape := strings.ReplaceAll(dynamicFlatResult, "$P", copyRecordPacket)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Unit%s(value:%s):%s{return %s;}function Run%s(x:uint64,y:uint64,n:uint32,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.ObserveFlat(a,b,n,flag,Unit%s);}`, f.name, f.name, f.name, f.items[1], f.name, strings.ReplaceAll(shape, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.name)
	}
	s.WriteString(`function result():int64{const rows:Array<Array<int64>>=[[20],[],[22]];const values=API.FlatDD(rows);return arrayRead(values,0).value+arrayRead(values,1).value;}`)
	return map[string]string{"core.kirsrc": dynamicFlatHelpers(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
