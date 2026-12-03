package cppfrontendtest

import (
	"fmt"
	"strings"
)

const checkedFixedPacket = `{items:Array<T>,run:(v:T)=>T,value:T}`
const checkedFixedResult = `{arrays:[10][3]T,values:[9]T,flags:[18]boolean,packets:[5]` + checkedFixedPacket + `,packetFlags:[4]boolean}`

func checkedFixedWriterCPP() string {
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	return "#include <array>\n#include <bit>\n#include <cstdint>\n#include <string>\n#include <type_traits>\n#include <vector>\n" + writer + `
template <typename T, std::size_t N> static void WriteValues(const std::array<T,N>& values){std::cout<<values.size()<<' ';for(const auto& value:values)WriteValue(value);}
`
}

func checkedFixedCore() string {
	var s strings.Builder
	s.WriteString(`export function Identity<T extends comparable>(v:T):T{return v;}
export function Read<T extends comparable,I extends integer>(xs:[3]T,i:I):{ok:boolean,value:T}{return arrayRead(xs,i);}
export function Write<T extends comparable,I extends integer>(xs:[3]T,i:I,v:T):{ok:boolean,value:[3]T}{return arrayWrite(xs,i,v);}`)
	fmt.Fprintf(&s, `export function ObserveChecked<T extends comparable>(a:T,b:T,index:int64,flag:boolean):%s{
 let input:[3]T=[a,b,a];const original=input;const empty:[0]T=[];`, checkedFixedResult)
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		fmt.Fprintf(&s, `const read%s=Read(input,%s(index));const write%s=Write(input,%s(index),b);`, typ, typ, typ, typ)
	}
	s.WriteString(`const absent=arrayRead(empty,uint64(-1));const absentWrite=arrayWrite(empty,index,b);let changed=writeint8.value;changed[0]=b;input[0]=b;
 const packet:` + checkedFixedPacket + `={items:[a,b],run:flag?Identity<T>:null,value:a};const packets=[packet];
 const replacement:` + checkedFixedPacket + `={items:[],run:null,value:b};const packetRead=arrayRead(packets,index);const packetWrite=arrayWrite(packets,index,replacement);const packetMiss=arrayRead(packets,uint64(-1));
 let modified=packetRead.value;modified.items=arrayWrite(modified.items,0,b).value;modified.value=b;modified.run=Identity<T>;
 return {arrays:[`)
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		fmt.Fprintf(&s, "write%s.value,", typ)
	}
	s.WriteString(`original,changed],values:[`)
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		fmt.Fprintf(&s, "read%s.value,", typ)
	}
	s.WriteString(`absent.value],flags:[`)
	for _, typ := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		fmt.Fprintf(&s, "read%s.ok,write%s.ok,", typ, typ)
	}
	s.WriteString(`absent.ok,absentWrite.ok],packets:[packet,packetRead.value,packetMiss.value,packetWrite.value[0],modified],packetFlags:[packetRead.ok,packetWrite.ok,packet.run!=null,packetRead.value.run!=null]};}`)
	return s.String()
}
func checkedFixedFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,index:int64,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.ObserveChecked(a,b,index,flag);}`, f.name, strings.ReplaceAll(checkedFixedResult, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	s.WriteString(`function result():int64{const values=[20,22];const a=arrayRead(values,0);const b=arrayRead(values,1);return a.value+b.value;}`)
	return map[string]string{"core.kirsrc": checkedFixedCore(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}
