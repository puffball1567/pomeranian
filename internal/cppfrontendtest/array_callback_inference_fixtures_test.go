package cppfrontendtest

import "strings"

const arrayCallbackInferenceCore = `export function Identity<T>(value:T):T{return value;}
export function Prefix<P,T>(value:T):T{return value;}
export function Default<T=uint8>(value:T):T{return value;}
export function Indexed<T,I extends integer>(value:T,index:I):T{return value;}
export function Odd<T>(value:T,index:int64):boolean{return index%2!=0;}
export function Pair<T>(value:T):T[2]{return [value,value];}
export function Many<T>(value:T):Array<T>{return [value,value];}
export function Compare<T>(left:T,right:T):int64{return 0;}
export function ReverseKey<T>(value:T,index:int64):int64{return -index;}
export function Count<T>(acc:int64,value:T):int64{return acc+1;}
export function Last<T>(acc:T,value:T):T{return value;}
export function Seed<A,T>(acc:A,value:T):A{return acc;}
export function Touch<T>(value:T):void{}
export const Arrow=<T>(value:T):T=>value;`

func arrayCallbackInferenceFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	s.WriteString(dynamicCollectionSource())
	for _, f := range collectionFixtures() {
		s.WriteString(strings.NewReplacer("$T", f.name).Replace(`
function Run$T(values:Array<$T>,fallback:$T):{arrays:Array<$T>[9];values:$T[4];metrics:int64[8]}{
 forEach(values,API.Touch);
 return {arrays:[map(values,API.Identity),map(values,API.Prefix<int8>),map(values,API.Default),map(values,API.Indexed),filter(values,API.Odd),flatMap(values,API.Pair),flatMap(values,API.Many),toSorted(values,API.Compare),toSortedBy(values,API.ReverseKey)],
 values:[reduce(values,API.Last,fallback),reduceRight(values,API.Last,fallback),findOr(values,API.Odd,fallback),findLastOr(values,API.Odd,fallback)],
 metrics:[every(values,API.Odd)?1:0,some(values,API.Odd)?1:0,findIndex(values,API.Odd),findLastIndex(values,API.Odd),countIf(values,API.Odd),reduce(values,API.Count,0),reduceRight(values,API.Count,0),int64(reduce(values,API.Seed,uint8(255)))]};}
function Fixed$T(values:$T[3],fallback:$T):{arrays:$T[3][3];values:$T[2];metrics:int64[3]}{
 forEach(values,API.Touch);
 return {arrays:[map(values,API.Identity),map(values,API.Arrow),toSortedBy(values,API.ReverseKey)],values:[reduce(values,API.Last,fallback),reduceRight(values,API.Last,fallback)],metrics:[countIf(values,API.Odd),reduce(values,API.Count,0),reduceRight(values,API.Count,0)]};}
`))
	}
	return map[string]string{"core.kirsrc": arrayCallbackInferenceCore, "left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`, "main.kirsrc": s.String()}
}
