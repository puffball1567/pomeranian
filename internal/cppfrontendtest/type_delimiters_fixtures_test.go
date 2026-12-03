package cppfrontendtest

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

func typeDelimitersSource(gap string) string {
	return strings.ReplaceAll(typeDelimitersTemplate, "$gap$", gap)
}

// The gap appears only at type-closing boundaries. Value operators and string
// bytes remain identical when comparing compact and spaced source programs.
const typeDelimitersTemplate = `
type Items=Array<int64>;
type Builder=(value:int64)=>Array<int64>;
function Identity<T>(value:T):T{return value;}
function Arrays(n:int64):int64{
 const xs:Array<int64>$gap$=[n,n+1];
 const build:(value:int64)=>Array<int64>$gap$=(value:int64):Array<int64>$gap$=>[value,value+1];
 const copied=Identity<Array<int64>$gap$>(xs);const built=build(n+2);
 return arrayRead(copied,0).value+arrayRead(copied,1).value+arrayRead(built,0).value+arrayRead(built,1).value;
}
function Maps(n:int64):int64{
 const empty:Map<int64,string>$gap$=new Map<int64,string>();
 const build=(key:int64):Map<int64,string>$gap$=>mapSet(empty,key,"owned\0🐱-012345678901234567890");
 const table:Map<int64,string>$gap$=build(n);
 return len(table)*100+len(mapGet(table,n).value)+len(empty);
}
function Owners(n:int64):int64{
 const item:Box<int64>$gap$=box(n);const view:Ref<int64>$gap$=boxRef(item);const absent:Ref<int64>$gap$=null;
 const found=refRead(view);const missing=refRead(absent);return found.value+(found.ok?10:0)+(missing.ok?100:0);
}
function Shared(n:int64):int64{
 let item:SharedBox<int64>$gap$=sharedBox(n);const weak:WeakBox<int64>$gap$=weakBox(item);const found=weakRead(weak);item=null;
 return found.value+(found.ok?10:0)+(weakRead(weak).ok?100:0);
}
class Holder{
 values:Array<int64>$gap$=[3,4];
 get copied():Array<int64>{return this.values;}
}
function Classes(n:int64):int64{
 const holder=new Holder();const copied:Array<int64>$gap$=holder.copied;
 const build:Builder=(value:int64):Array<int64>$gap$=>[value];
 return arrayRead(copied,0).value+arrayRead(copied,1).value+arrayRead(build(n),0).value;
}
const WIDTH:uint64=uint64(8)>>uint8(1);
const COMPARE:boolean=uint8(8)>=uint8(3);
type Bytes=[WIDTH]uint8;
function Extents(n:int64):int64{
 const a=stringToBytes<8>>1>("abcd");const b=stringToBytes<8>=3?4:2>("abcd");
 const c:Bytes=[1,2,3,4];return int64(a[0])+int64(b[3])+int64(c[2])+(COMPARE?1:0)+n;
}
function Strings(n:int64):int64{const text=">= >>= >=>";return len(text)+len(` + "`raw>=>>=>:${n>=0?n>>1:n}`" + `);}
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Guards(n:int64):uint64{
 Reset();const values=[n];values[0]>=0?Mark(1):Mark(2);
 const info={value:n};info.value>=0?Mark(3):Mark(4);n>=0?Mark(5):Mark(6);return Trace();
}
function result():int64{return Arrays(1);}`

func typeDelimitersExpected(n int64) []int64 {
	selected := n
	if n >= 0 {
		selected = n >> 1
	}
	return []int64{n*4 + 6, 100 + int64(len("owned\x00🐱-012345678901234567890")), n + 10, n + 10, n + 7, 201 + n, int64(len(">= >>= >=>") + len("raw>=>>=>:"+strconv.FormatInt(selected, 10)))}
}

func typeDelimiterOperatorsSource() string {
	var source strings.Builder
	for _, f := range collectionFixtures()[:8] {
		fmt.Fprintf(&source, `function Shift%s(seed:uint64,count:uint8):{scalar:%s,element:%s,field:%s,nested:%s,binary:%s,comparison:boolean,precedence:%s}{
let scalar=%s(seed);scalar>>=count;
let values:[2]%s=[%s(seed),%s(seed+uint64(1))];const index=seed&uint64(1);values[index]>>=count;
let record:{value:%s,items:[2]%s}={value:%s(seed),items:[%s(seed),%s(seed+uint64(1))]};record.value>>=count;record.items[index]>>=count;
let mixed:[2]{value:%s}=[{value:%s(seed)},{value:%s(seed+uint64(1))}];mixed[index].value>>=count;
return {scalar,element:values[index],field:record.value,nested:mixed[index].value,binary:%s(seed)>>count,comparison:%s(seed)>=%s(seed+uint64(1)),precedence:%s(seed)>>count+uint8(1)};}
`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name,
			f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
	}
	source.WriteString("function result():int64{return 0;}")
	return source.String()
}

type typeDelimiterOperatorInput struct {
	seed  uint64
	count uint8
}

func typeDelimiterOperatorInputs() []typeDelimiterOperatorInput {
	var rows []typeDelimiterOperatorInput
	for _, seed := range []uint64{0, 1, 127, 128, 255, 256, 32767, 32768, 1 << 31, 1 << 32, 1 << 63, ^uint64(0)} {
		for _, count := range []uint8{0, 1, 7, 8, 15, 16, 31, 32, 63, 64, 65, 127, 255} {
			rows = append(rows, typeDelimiterOperatorInput{seed, count})
		}
	}
	rng := rand.New(rand.NewSource(186931))
	seen := map[typeDelimiterOperatorInput]bool{}
	for _, row := range rows {
		seen[row] = true
	}
	for len(rows) < 256 {
		row := typeDelimiterOperatorInput{rng.Uint64(), uint8(rng.Uint32())}
		if !seen[row] {
			seen[row] = true
			rows = append(rows, row)
		}
	}
	return rows
}

func typeDelimiterShiftExpected[T fixedInteger](row typeDelimiterOperatorInput) []collectionValue {
	first := T(row.seed)
	element := T(row.seed + (row.seed & 1))
	scalar := first
	scalar >>= row.count
	element >>= row.count
	return []collectionValue{collectionToken(scalar), collectionToken(element), collectionToken(scalar), collectionToken(element), collectionToken(first >> row.count), collectionToken(first >= T(row.seed+1)), collectionToken(first >> (row.count + 1))}
}

func typeDelimiterOperatorsExpected(out *strings.Builder, row typeDelimiterOperatorInput) {
	profiles := [][]collectionValue{typeDelimiterShiftExpected[int8](row), typeDelimiterShiftExpected[int16](row), typeDelimiterShiftExpected[int32](row), typeDelimiterShiftExpected[int64](row), typeDelimiterShiftExpected[uint8](row), typeDelimiterShiftExpected[uint16](row), typeDelimiterShiftExpected[uint32](row), typeDelimiterShiftExpected[uint64](row)}
	for _, values := range profiles {
		for _, value := range values {
			fmt.Fprint(out, value.token, " ")
		}
	}
	out.WriteByte('\n')
}

const typeDelimiterFreestandingSource = `
const WIDTH:int64=8>>1;
function Evaluate(seed:int64):int64{let value=seed;value>>=1;return (value>=0?value:~value)+WIDTH;}
function result():int64{return Evaluate(7);}`
