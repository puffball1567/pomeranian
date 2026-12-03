package cppfrontendtest

import (
	"fmt"
	"strings"
)

const arrayReadResult = `{fixed:[8][4]T,dynamic:[6]Array<T>}`
const arrayReadHelpers = `
export function ReadRows<T extends comparable>(a:T,b:T):[2][2]T{return [[a,b],[b,a]];}
export function ReadPair<T extends comparable>(a:T,b:T):[2]T{return [a,b];}
export function ReadDynamic<T extends comparable>(a:T,b:T):Array<Array<T>>{return [[a,b],[],[b]];}
export function ObserveReads<T extends comparable>(a:T,b:T,n:uint32,flag:boolean):{fixed:[8][4]T,dynamic:[6]Array<T>}{
 const rows:[2][2]T=[[a,b],[b,a]];const saved={inner:{rows:rows},value:a};const cube=[rows,rows];
 const pair:[2]T=[a,b];const other:[2]T=[b,a];
 const fixed=[flat(rows),flat(saved.inner.rows),flat(ReadRows(a,b)),flat(cube[flag?0:1]),repeat(a,4),repeat(saved.value,4),concat(pair,other),concat(pair,ReadPair(b,a))];
 const dynamicRows:Array<Array<T>>=[[a,b],[],[b]];const record={rows:dynamicRows};const collection:Array<Array<Array<T>>>=[dynamicRows];
 let repeated:Array<T>=[];for(let i:uint32=0;i<n;i++){repeated=concat(repeated,flat(dynamicRows));}
 const dynamic=[flat(dynamicRows),flat(record.rows),flat(ReadDynamic(a,b)),flat(arrayRead(collection,flag?0:1).value),flat(flag?dynamicRows:ReadDynamic(a,b)),repeated];
 return {fixed:fixed,dynamic:dynamic};
}
`

func arrayReadFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,n:uint32,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.ObserveReads(a,b,n,flag);}`, f.name, strings.ReplaceAll(arrayReadResult, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	s.WriteString(`function result():int64{const rows=[[20,22]];return flat(rows)[0]+flat(rows)[1];}`)
	return map[string]string{"core.kirsrc": arrayReadHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
