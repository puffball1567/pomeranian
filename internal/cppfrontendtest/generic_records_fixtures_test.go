package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericRecordHelpers = `
export function Pack<T extends comparable,U extends comparable>(a:T,b:U):{first:T,second:U}{return {second:b,first:a};}
export function Swap<T extends comparable,U extends comparable>(p:{first:T,second:U}):{first:U,second:T}{return Pack(p.second,p.first);}
export function ForwardPair<T extends comparable,U extends comparable>(p:{first:T,second:U}):{first:T,second:U}{return Pack(p.first,p.second);}
export function Replace<T extends comparable>(p:{nested:{value:T},rows:[2]{value:T}},next:T):{nested:{value:T},rows:[2]{value:T}}{let q=p;q.nested.value=next;q.rows[0].value=next;return q;}
export function Grid<T extends comparable>(rows:[2]{value:T}):[2]{value:T}{return [rows[1],rows[0]];}
export function Same<T extends comparable>(a:{value:T},b:{value:T}):boolean{return a==b;}
export function SameRows<T extends comparable>(a:[2]{value:T},b:[2]{value:T}):boolean{return a==b;}
export function SamePair<T extends comparable,U extends comparable>(a:{first:T,second:U},b:{first:T,second:U}):boolean{return a==b;}
export function Snapshot<T extends comparable>(p:{value:T},fallback:{value:T}=p):{value:T}{return fallback;}
export function Forward<T extends comparable>(p:{value:T}):{value:T}{return Snapshot(p);}
`

func genericRecordFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		a, b := strings.ReplaceAll(f.items[0], "seed", "x"), strings.ReplaceAll(f.items[0], "seed", "y")
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64):{values:[16]%s,flags:[4]boolean}{const a:%s=%s;const b:%s=%s;
const pair=API.Pack(a,(x&uint64(1))!=uint64(0));const swapped=API.Swap(pair);const forwarded=API.ForwardPair(pair);
const original={nested:{value:a},rows:[{value:a},{value:b}]};const changed=API.Replace(original,b);const mirror=API.Grid(original.rows);
const defaulted=API.Snapshot({value:a});const callback:(p:{value:%s})=>{value:%s}=API.Forward;const copied=callback({value:b});const explicit=API.Pack<%s,%s>(a,b);
return {values:[a,b,pair.first,swapped.second,changed.nested.value,changed.rows[0].value,changed.rows[1].value,original.nested.value,original.rows[0].value,original.rows[1].value,mirror[0].value,mirror[1].value,defaulted.value,copied.value,forwarded.first,explicit.second],flags:[API.Same({value:a},{value:b}),API.Same({value:a},{value:a}),API.SameRows(original.rows,original.rows),API.SamePair(pair,pair)]};}
`, f.name, f.name, f.name, a, f.name, b, f.name, f.name, f.name, f.name)
	}
	s.WriteString(`function result():int64{return API.Pack(20,22).first+API.Swap({first:20,second:22}).first;}`)
	return map[string]string{"core.kirsrc": genericRecordHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
