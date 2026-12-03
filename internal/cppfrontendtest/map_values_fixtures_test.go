package cppfrontendtest

import (
	"fmt"
	"strings"
)

const mapValuePacket = `{items:Array<T>,pair:[2]T,run:(v:T)=>T,value:T}`
const mapValueResult = `{packets:[12]` + mapValuePacket + `,rows:[4]Array<T>,pairs:[3][2]T,flags:[6]boolean,counts:[8]int64,called:T}`
const mapValueTemplate = `
export function Identity<T extends comparable>(v:T):T{return v;}
export function Read<T extends comparable>(table:Map<string,$P>,key:string):$P{return mapGet(table,key).value;}
export function Observe<T extends comparable>(a:T,b:T,flag:boolean):$R{
 const first:$P={items:[a,b],pair:[a,b],run:flag?Identity<T>:null,value:a};
 const second:$P={items:[b],pair:[b,a],run:null,value:b};
 let table=new Map<string,$P>();table=mapSet(table,"alpha",first);const saved=table;table=mapSet(table,"beta\0🐱",second);
 const got=mapGet(table,"alpha");let local=got.value;local.items=arrayWrite(local.items,0,b).value;local.pair[0]=b;local.value=b;local.run=null;
 const replaced=mapSet(table,"alpha",second);const deleted=mapDelete(replaced,"beta\0🐱");
 const keys:Array<string>=["alpha","beta\0🐱","alpha"];const values:Array<$P>=[first,second,second];
 const bulk=mapFromArrays(keys,values);const mismatch=mapFromArrays(keys,slice(values,0,1));
 const entries=mapEntries(table);const reconstructed=mapFromEntries(entries);const constructed=new Map<string,$P>(entries);const merged=mapMerge(saved,bulk.value);const snapshot=mapValues(saved);
 const arrayTable=mapSet(new Map<string,Array<T>>(),"row",[a,b]);const row=mapGet(arrayTable,"row").value;
 const pairTable=mapSet(new Map<int8,[2]T>(),int8(-1),[a,b]);let pair=mapGet(pairTable,int8(-1)).value;pair[0]=b;
 const fnTable=mapSet(new Map<boolean,(v:T)=>T>(),true,Identity<T>);
 return {packets:[first,got.value,local,Read(saved,"alpha"),Read(replaced,"alpha"),Read(deleted,"beta\0🐱"),Read(reconstructed,"alpha"),Read(constructed,"beta\0🐱"),Read(merged,"alpha"),Read(bulk.value,"alpha"),Read(mismatch.value,"alpha"),arrayRead(snapshot,0).value],
 rows:[row,arrayWrite(row,0,b).value,mapGet(arrayTable,"missing").value,arrayRead(mapValues(arrayTable),0).value],pairs:[mapGet(pairTable,int8(-1)).value,pair,mapGet(pairTable,int8(1)).value],
 flags:[got.ok,bulk.ok,mismatch.ok,mapGet(deleted,"beta\0🐱").ok,mapGet(fnTable,false).value!=null,mapGet(fnTable,true).value!=null],
 counts:[len(saved),len(table),len(replaced),len(deleted),entries.length,mapValues(table).length,len(reconstructed),len(mismatch.value)],called:(mapGet(fnTable,flag).value??Identity<T>)(b)};
}
`

func mapValueCore() string {
	return strings.NewReplacer("$P", mapValuePacket, "$R", mapValueResult).Replace(mapValueTemplate)
}
func mapValueFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.Observe(a,b,flag);}`, f.name, strings.ReplaceAll(mapValueResult, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	s.WriteString(`function result():int64{const table=mapSet(new Map<string,Array<int64>>(),"answer",[20,22]);const row=mapGet(table,"answer").value;return arrayRead(row,0).value+arrayRead(row,1).value;}`)
	return map[string]string{"core.kirsrc": mapValueCore(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}

const mapValueKeyResult = `{rows:[5]Array<string>,flags:[5]boolean,counts:[3]int64,called:[3]int64}`

func mapValueKeysSource() string {
	var s strings.Builder
	s.WriteString(`function Inc(v:int64):int64{return v+1;}function Dec(v:int64):int64{return v-1;}function Same(v:int64):int64{return v;}`)
	for _, k := range collectionFixtures() {
		if k.name == "float32" || k.name == "float64" {
			continue
		}
		fmt.Fprintf(&s, `function Keys%s(seed:uint64,n:uint32):%s{const keys:Array<%s>=[%s];const data:Array<Array<string>>=[["first\0🐱-owned-012345678901234567890"],[],["last-owned-012345678901234567890"],["a","b"],["tail"]];const count=int64(n%%6);const made=mapFromArrays(slice(keys,0,count),slice(data,0,count));const entries=mapEntries(made.value);const copied=new Map<%s,Array<string>>(entries);const r0=mapGet(copied,arrayRead(keys,0).value);const r1=mapGet(copied,arrayRead(keys,1).value);const r2=mapGet(copied,arrayRead(keys,2).value);const r3=mapGet(copied,arrayRead(keys,3).value);const r4=mapGet(copied,arrayRead(keys,4).value);let functions=new Map<string,(v:int64)=>int64>();functions=mapSet(functions,"inc",Inc);functions=mapSet(functions,"dec",Dec);const v=int64(seed);return {rows:[r0.value,r1.value,r2.value,r3.value,r4.value],flags:[r0.ok,r1.ok,r2.ok,r3.ok,r4.ok],counts:[len(made.value),entries.length,len(copied)],called:[(mapGet(functions,"inc").value??Same)(v),(mapGet(functions,"dec").value??Same)(v),(mapGet(functions,"missing").value??Same)(v)]};}`, k.name, mapValueKeyResult, k.name, strings.Join(k.items, ","), k.name)
	}
	s.WriteString(`function result():int64{return 42;}`)
	return s.String()
}
