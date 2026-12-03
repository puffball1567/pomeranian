package cppfrontendtest

import (
	"fmt"
	"strings"
)

func enumContainerFiles() map[string]string {
	var types, core, main strings.Builder
	core.WriteString(`import type * as Types from "./types.kirsrc";export function Copy<T extends comparable>(xs:Array<T>):Array<T>{return xs;}`)
	main.WriteString(`import * as Core from "./core.kirsrc";`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&types, `export type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;export type List%s=Array<E%s>;export type Table%s=Map<string,E%s>;export type Packet%s={items:List%s,pair:[2]E%s,run:(v:E%s)=>E%s,value:E%s};`, p.name, p.name, p.source, p.name, p.name, p.name, p.name, p.name, p.name, p.name, p.name, p.name, p.name)
		fmt.Fprintf(&core, `import cpp {Zero%s,Echo%s} from "enums";`, p.name, p.name)
		core.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Identity$N(v:Types.E$N):Types.E$N{return v;}
export function Run$N(x:uint64,y:uint64):[64]uint64{
 const a=Echo$N(enumFromValue<Types.E$N>($T(x)));const b=enumFromValue<Types.E$N>($T(y));const zero=Zero$N();
 let xs:Types.List$N=[a,b];const saved=Copy(xs);xs=append(xs,a,zero);const appended=xs;
 const write=arrayWrite(xs,0,b);xs=write.value;const missing=arrayRead(xs,-1);const huge=arrayRead(xs,uint64(18446744073709551615));const badWrite=arrayWrite(xs,99,a);
 const reversed=toReversed(xs);const clipped=slice(xs,-3,99);const tail:Types.List$N=[b];const joined=concat(saved,tail);
 let total:uint64=0;let count:uint64=0;for(const v of xs){count++;if(count>uint64(4)){break;}total+=uint64(enumValue(v));xs=arrayWrite(xs,int64(count),zero).value;xs=append(xs,zero);}
 let table:Types.Table$N=new Map<string,Types.E$N>();table=mapSet(table,"a\0b",a);const frozen=table;table=mapSet(table,"second",b);
 const got=mapGet(table,"a\0b");const absent=mapGet(table,"missing");const replaced=mapSet(table,"a\0b",b);const deleted=mapDelete(replaced,"second");
 const entries=mapEntries(table);const round=mapFromEntries(entries);const vals=mapValues(table);const keys=mapKeys(table);let valueSum:uint64=0;for(const v of vals){valueSum+=uint64(enumValue(v));}
 const bulkKeys:Array<string>=["a\0b","other","a\0b"];const bulkValues:Types.List$N=[a,b,b];const bulk=mapFromArrays(bulkKeys,bulkValues);const mismatch=mapFromArrays(bulkKeys,slice(bulkValues,0,1));const merged=mapMerge(frozen,bulk.value);
 const packet:Types.Packet$N={items:saved,pair:[a,b],run:Identity$N,value:a};const packets=mapSet(new Map<int64,Types.Packet$N>(),-1,packet);const fetched=mapGet(packets,-1);let local=fetched.value;
 local.items=arrayWrite(local.items,0,b).value;local.pair[0]=b;local.run=null;local.value=b;const original=mapGet(packets,-1).value;
 const packetArray:Array<Types.Packet$N>=[packet];let picked=arrayRead(packetArray,0).value;picked.items=append(picked.items,b);picked.pair[1]=a;const again=arrayRead(packetArray,0).value;
 const functions=mapSet(new Map<boolean,(v:Types.E$N)=>Types.E$N>(),true,Identity$N);const called=(mapGet(functions,true).value??Identity$N)(b);
 const rows:Array<Types.List$N>=[saved,tail];let changedRows=rows;changedRows=arrayWrite(changedRows,0,append(arrayRead(changedRows,0).value,b)).value;
 const rowMap=mapSet(new Map<uint8,Types.List$N>(),uint8(1),saved);let localRow=mapGet(rowMap,uint8(1)).value;localRow=arrayWrite(localRow,1,a).value;
 const actions:Array<(v:Types.E$N)=>Types.E$N>=[Identity$N];const invoked=(arrayRead(actions,0).value??Identity$N)(a);const noPacket=mapGet(packets,99).value;
 return [uint64(xs.length),uint64(saved.length),uint64(enumValue(arrayRead(saved,0).value)),uint64(enumValue(arrayRead(saved,1).value)),uint64(enumValue(arrayRead(appended,0).value)),write.ok?1:0,
 uint64(enumValue(arrayRead(xs,0).value)),uint64(enumValue(arrayRead(reversed,0).value)),uint64(enumValue(arrayRead(reversed,3).value)),uint64(clipped.length),uint64(enumValue(arrayRead(clipped,0).value)),uint64(enumValue(arrayRead(clipped,1).value)),
 uint64(joined.length),uint64(enumValue(arrayRead(joined,2).value)),missing.ok?1:0,uint64(enumValue(missing.value)),huge.ok?1:0,uint64(enumValue(huge.value)),badWrite.ok?1:0,uint64(badWrite.value.length),
 uint64(indexOf(saved,a)),uint64(lastIndexOf(append(saved,a),a)),includes(saved,b)?1:0,total,uint64(enumValue(arrayRead(xs,4).value)),count,
 uint64(len(frozen)),uint64(enumValue(mapGet(frozen,"a\0b").value)),uint64(len(table)),got.ok?1:0,uint64(enumValue(got.value)),absent.ok?1:0,uint64(enumValue(absent.value)),uint64(enumValue(mapGet(replaced,"a\0b").value)),
 uint64(len(deleted)),mapGet(deleted,"second").ok?1:0,uint64(enumValue(mapGet(round,"a\0b").value)),uint64(enumValue(mapGet(round,"second").value)),uint64(entries.length),uint64(vals.length),valueSum,uint64(keys.length),
 bulk.ok?1:0,uint64(enumValue(mapGet(bulk.value,"a\0b").value)),uint64(len(bulk.value)),mismatch.ok?1:0,uint64(len(mismatch.value)),uint64(enumValue(mapGet(merged,"a\0b").value)),
 uint64(enumValue(arrayRead(original.items,0).value)),uint64(enumValue(original.pair[0])),uint64(enumValue(original.value)),original.run!=null?1:0,uint64(enumValue(arrayRead(local.items,0).value)),local.run==null?1:0,
 uint64(again.items.length),uint64(enumValue(again.pair[1])),fetched.ok?1:0,uint64(enumValue(called)),uint64(arrayRead(rows,0).value.length),uint64(arrayRead(changedRows,0).value.length),
 uint64(enumValue(arrayRead(mapGet(rowMap,uint8(1)).value,1).value)),uint64(enumValue(invoked)),uint64(noPacket.items.length),noPacket.run==null?1:0];}`))
	}
	core.WriteString(`import cpp {Reset,Step,Trace,Calls} from "enums";
export function Effects():[8]uint64{Reset();const initial:Types.ListU8=[Step(uint8(1)),Step(uint8(2))];const saved=initial;const values=append(initial,Step(uint8(3)),Step(uint8(4)));const table=mapSet(new Map<string,Types.EU8>(),"mode",Step(uint8(5)));return [uint64(enumValue(arrayRead(saved,0).value)),uint64(enumValue(arrayRead(saved,1).value)),uint64(values.length),uint64(enumValue(arrayRead(values,3).value)),uint64(enumValue(mapGet(table,"mode").value)),Trace(),Calls(),mapGet(table,"absent").ok?1:0];}`)
	main.WriteString(`function Evaluate(x:uint64,y:uint64):[520]uint64{return [`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&main, "...Core.Run%s(x,y),", p.name)
	}
	main.WriteString(`...Core.Effects()];}function result():int64{return int64(Evaluate(20,22)[518])+37;}`)
	return map[string]string{"types.kirsrc": types.String(), "core.kirsrc": core.String(), "main.kirsrc": main.String()}
}
