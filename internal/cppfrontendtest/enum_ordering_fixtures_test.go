package cppfrontendtest

import (
	"fmt"
	"strings"
)

const enumOrderingGenerics = `
export function Lower<T extends ordered>(a:T,b:T=a):T{return a<=b?a:b;}
export function Forward<T extends ordered,U extends ordered=T>(a:U,b:U):U{const lower:(x:U,y:U)=>U=Lower<U>;return lower(a,b);}
export function Compare<T extends ordered>(a:T,b:T):[6]boolean{return [a==b,a!=b,a<b,a<=b,a>b,a>=b];}
export function Minimum<T extends ordered>(head:T,...xs:Array<T>):T{let value=head;for(const v of xs){if(v<value){value=v;}}return value;}
`

func enumOrderingFiles() map[string]string {
	var types, core, main strings.Builder
	core.WriteString(`import type * as Types from "./types.kirsrc";import {clamp,inRange} from "std/numeric";` + enumOrderingGenerics)
	main.WriteString(`import * as Core from "./core.kirsrc";function Evaluate(x:uint64,y:uint64):[464]uint64{return [`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&types, `export type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;export type Row%s={key:E%s,id:uint64,values:Array<E%s>};`, p.name, p.name, p.source, p.name, p.name, p.name)
		core.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Key$N(row:Types.Row$N):Types.E$N{return row.key;}
function Desc$N(a:Types.E$N,b:Types.E$N):int64{return a<b?1:(a>b?-1:0);}
function Empty$N<T extends ordered=Types.E$N>():Array<T>{return [];}
export function Run$N(x:uint64,y:uint64):[55]uint64{
 const a=enumFromValue<Types.E$N>($T(x));const b=enumFromValue<Types.E$N>($T(y));const zero=enumFromValue<Types.E$N>($T(0));
 const original:[5]Types.E$N=[a,b,zero,a,b];const dynamic:Array<Types.E$N>=[a,b,zero,a,b];
 const fixed=toSorted(original);const grown=toSorted(dynamic);const descending=toSorted(dynamic,Desc$N);
 const rows:[5]Types.Row$N=[{key:a,id:0,values:[a]},{key:b,id:1,values:[b]},{key:zero,id:2,values:[zero]},{key:a,id:3,values:[a]},{key:b,id:4,values:[b]}];
 const dynamicRows:Array<Types.Row$N>=[...rows];const fixedKeys=toSortedBy(rows,Key$N);const dynamicKeys=toSortedBy(dynamicRows,Key$N);
 let local=arrayRead(dynamicKeys,0).value;local.values=append(local.values,b);local.key=zero;local.id=99;
 const comparisons=Compare(a,b);const bound:(v:Types.E$N,lo:Types.E$N,hi:Types.E$N)=>Types.E$N=clamp;
 const empty:[0]Types.E$N=[];const emptyDynamic=Empty$N();const singleton:Array<Types.E$N>=[a];
 return [uint64(enumValue(fixed[0])),uint64(enumValue(fixed[1])),uint64(enumValue(fixed[2])),uint64(enumValue(fixed[3])),uint64(enumValue(fixed[4])),
 uint64(enumValue(arrayRead(grown,0).value)),uint64(enumValue(arrayRead(grown,1).value)),uint64(enumValue(arrayRead(grown,2).value)),uint64(enumValue(arrayRead(grown,3).value)),uint64(enumValue(arrayRead(grown,4).value)),
 fixedKeys[0].id,fixedKeys[1].id,fixedKeys[2].id,fixedKeys[3].id,fixedKeys[4].id,
 arrayRead(dynamicKeys,0).value.id,arrayRead(dynamicKeys,1).value.id,arrayRead(dynamicKeys,2).value.id,arrayRead(dynamicKeys,3).value.id,arrayRead(dynamicKeys,4).value.id,
 uint64(enumValue(arrayRead(descending,0).value)),uint64(enumValue(arrayRead(descending,1).value)),uint64(enumValue(arrayRead(descending,2).value)),uint64(enumValue(arrayRead(descending,3).value)),uint64(enumValue(arrayRead(descending,4).value)),
 uint64(enumValue(original[0])),uint64(enumValue(original[1])),uint64(enumValue(original[2])),uint64(enumValue(original[3])),uint64(enumValue(original[4])),
 uint64(enumValue(arrayRead(dynamic,0).value)),uint64(enumValue(arrayRead(dynamic,1).value)),uint64(enumValue(arrayRead(dynamic,2).value)),uint64(enumValue(arrayRead(dynamic,3).value)),uint64(enumValue(arrayRead(dynamic,4).value)),
 comparisons[0]?1:0,comparisons[1]?1:0,comparisons[2]?1:0,comparisons[3]?1:0,comparisons[4]?1:0,comparisons[5]?1:0,
 uint64(enumValue(Lower(a))),uint64(enumValue(Forward<Types.E$N>(a,b))),uint64(enumValue(Minimum(a,b,zero))),uint64(enumValue(clamp(a,b,zero))),inRange(a,b,zero)?1:0,uint64(enumValue(bound(a,b,zero))),
 uint64(len(toSorted(empty))),uint64(toSorted(emptyDynamic).length),uint64(enumValue(arrayRead(toSorted(singleton),0).value)),
 uint64(rows[0].values.length),uint64(arrayRead(dynamicKeys,0).value.values.length),uint64(local.values.length),rows[0].id,local.id];}
`))
		fmt.Fprintf(&main, "...Core.Run%s(x,y),", p.name)
	}
	core.WriteString(enumOrderingEffects)
	main.WriteString(`...Core.DefaultEffects(),...Core.KeyEffects()];}function result():int64{return 42;}`)
	return map[string]string{"types.kirsrc": types.String(), "core.kirsrc": core.String(), "main.kirsrc": main.String()}
}

const enumOrderingEffects = `import cpp {Reset,Step,Trace,Calls} from "enums";
export function DefaultEffects():[8]uint64{
 Reset();const f=toSorted([Step(uint8(3)),Step(uint8(1)),Step(uint8(2))]);const trace=Trace();const calls=Calls();
 Reset();const input:Array<Types.EU8>=[Step(uint8(3)),Step(uint8(1)),Step(uint8(2))];const d=toSorted(input);
 return [trace,calls,uint64(enumValue(f[0])),uint64(enumValue(f[2])),Trace(),Calls(),uint64(enumValue(arrayRead(d,0).value)),uint64(enumValue(arrayRead(d,2).value))];
}
export function KeyEffects():[16]uint64{
 const key=(v:uint64,i:int64):Types.EU8=>Step(uint8(i+1)%uint8(2));
 Reset();const fixed=toSortedBy([uint64(0),uint64(1),uint64(2)],key);const empty:[0]uint64=[];const fixedEmpty=toSortedBy(empty,key);const trace=Trace();const calls=Calls();
 Reset();const input:Array<uint64>=[0,1,2];const dynamic=toSortedBy(input,key);const emptyDynamic:Array<uint64>=[];const dynamicEmpty=toSortedBy(emptyDynamic,key);
 return [trace,calls,fixed[0],fixed[1],fixed[2],uint64(len(fixedEmpty)),calls,trace,Trace(),Calls(),arrayRead(dynamic,0).value,arrayRead(dynamic,1).value,arrayRead(dynamic,2).value,uint64(dynamicEmpty.length),Calls(),Trace()];
}`
