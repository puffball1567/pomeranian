package cppfrontendtest

import (
	"fmt"
	"strings"
)

const nestedStorageResult = `{packets:[12]Array<$P>,extracted:[6]$P,rows:[8]Array<Array<T>>,projects:[12]Array<T>,extractedProjects:[6]T,present:[12]Array<boolean>,callbackResult:T,metrics:[8]int64,valid:[7]boolean}`
const nestedStorageTemplate = `
export function Row<T extends comparable>(value:T):Array<T>{return [value];}
export function RowCopy<T extends comparable>(value:Array<T>):Array<T>{return value;}
export function PacketItems<T extends comparable>(value:$P):Array<T>{return value.items;}
export function PacketKeep<T extends comparable>(value:$P,index:int64):boolean{return index%2==0;}
export function PacketKey<T extends comparable>(value:$P):int64{return value.items.length;}
export function PacketTwice<T extends comparable>(value:$P):[2]$P{return [value,value];}
export function PacketProjects<T extends comparable>(values:Array<$P>):Array<T>{return map(values,Project<T>);}
export function PacketPresence<T extends comparable>(values:Array<$P>):Array<boolean>{return map(values,Has<T>);}
export function ObserveNested<T extends comparable>(a:T,b:T,n:uint32,flag:boolean,callback:(value:T)=>T):$R{
 const original:Array<$P>=[Make(a,[a,b],flag?callback:Identity<T>),Empty(b),Make(b,[b],Identity<T>)];
 let replacement=Change(arrayRead(original,0).value,b);replacement.items=append(replacement.items,a);
 const changed=arrayWrite(original,0,replacement).value;
 const cloned=Identity<Array<$P>>(original);
 const mapped=map(original,Copy<T>);const filtered=filter(original,PacketKeep<T>);
 const doubled=flatMap(original,PacketTwice<T>);const sorted=toSortedBy(changed,PacketKey<T>);
 const joined=concat(slice(original,0,1),toReversed(original));const spliced=toSpliced(original,1,1,replacement);
 const popped=arrayPop(original);const shifted=arrayShift(original);const removed=arrayRemoveAt(original,1);const missed=arrayRemoveAt(original,-1);
 const first=find(original,PacketKeep<T>);const last=findLast(original,PacketKeep<T>);
 const packets=[original,changed,cloned,mapped,filtered,doubled,sorted,joined,spliced,popped.rest,shifted.rest,removed.rest];
 const extracted=[popped.value,shifted.value,removed.value,missed.value,last.value,first.value];
 const initialRows:Array<Array<T>>=[[a,b],[],[b]];const mappedRows=map(initialRows,RowCopy<T>);
 const values:Array<T>=[a,b];const chunks=map(values,Row<T>);const reversed=toReversed(initialRows);
 const replacementRow:Array<T>=[b,a,b];const changedRows=arrayWrite(initialRows,0,replacementRow).value;
 const insertedRow:Array<T>=[a];const insertedRows=toSpliced(initialRows,1,0,insertedRow);const emptyRows:Array<Array<T>>=[];
 let repeated:Array<Array<T>>=[];const pair:Array<T>=[a,b];for(let i:uint32=0;i<n;i++){repeated=append(repeated,pair);}
 const rows=[initialRows,mappedRows,chunks,changedRows,reversed,insertedRows,emptyRows,repeated];
 const callbacks:Array<(value:T)=>T>=[flag?callback:Identity<T>,null,Identity<T>];const selected=arrayRead(callbacks,n);
 return {packets:packets,extracted:extracted,rows:rows,projects:map(packets,PacketProjects<T>),extractedProjects:map(extracted,Project<T>),present:map(packets,PacketPresence<T>),callbackResult:(selected.value??Identity<T>)(a),metrics:[findIndex(original,PacketKeep<T>),findLastIndex(original,PacketKeep<T>),countIf(original,PacketKeep<T>),len(flatMap(original,PacketItems<T>)),len(repeated),indexOf(values,a),lastIndexOf(values,b),includes(values,a)?1:0],valid:[popped.ok,shifted.ok,removed.ok,missed.ok,last.ok,first.ok,selected.ok]};
}
`

func nestedStorageHelpers() string {
	return copyRecordHelpers() + strings.NewReplacer("$P", copyRecordPacket, "$R", strings.ReplaceAll(nestedStorageResult, "$P", copyRecordPacket)).Replace(nestedStorageTemplate)
}
func nestedStorageFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	shape := strings.ReplaceAll(nestedStorageResult, "$P", copyRecordPacket)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Unit%s(value:%s):%s{return %s;}function Run%s(x:uint64,y:uint64,n:uint32,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.ObserveNested(a,b,n,flag,Unit%s);}`, f.name, f.name, f.name, f.items[1], f.name, strings.ReplaceAll(shape, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.name)
	}
	s.WriteString(`function result():int64{const rows:Array<Array<int64>>=[[20,22]];return arrayRead(arrayRead(rows,0).value,0).value+arrayRead(arrayRead(rows,0).value,1).value;}`)
	return map[string]string{"core.kirsrc": nestedStorageHelpers(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
func nestedStorageInputs() [][2]uint64 {
	var rows [][2]uint64
	for i, row := range genericUpdateInputs() {
		if i >= 1024 || (i/32+i%32)%4 == 0 {
			rows = append(rows, row)
		}
	}
	return rows
}
