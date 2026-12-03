package cppfrontendtest

import (
	"fmt"
	"strings"
)

const localClassAliasResult = `{values:[4]T,rows:[2]Array<T>,tables:[2]Map<string,T>,pair:[2]T,counts:[3]int64}`

func localClassAliasSource() string {
	var source strings.Builder
	source.WriteString(`class Other{static readonly width:int64=3;static Read():int64{return 9;}}`)
	for _, f := range collectionFixtures() {
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"), "$R", strings.ReplaceAll(localClassAliasResult, "T", f.name))
		source.WriteString(replace.Replace(`
function Identity$T(value:$T):$T{return value;}
class Holder$T{
 value:$T;items:Array<$T>;table:Map<string,$T>;
 static readonly width:uint8=2;
 static Make(a:$T,b:$T):Holder$T{return new Holder$T(a,[a,b],mapSet(new Map<string,$T>(),"leaf",a));}
 static get action():(value:$T)=>$T{return Identity$T;}
 static get empty():Map<string,$T>{return new Map<string,$T>();}
}
function Run$T(x:uint64,y:uint64):$R{
 type Local=Holder$T;type Again=Local;type Pair=[Again.width]$T;
 const a:$T=$A;const b:$T=$B;
 const original:Again=Local["Make"](a,b);
 const saved=Again.action;
 const captured=():$T=>Local.action(original.value);
 let changed:Again=original;changed.value=b;
 changed.items=arrayWrite(changed.items,0,b).value;
 changed.table=mapSet(changed.table,"leaf",b);
 let count=int64(Local.width);
 {type Local=Other;type Triple=[Local.width]int64;const xs:Triple=[1,2,3];count=len(xs);Local.Read();}
 type Restored=[Local.width]$T;
 const pair:Restored=[original.value,saved(b)];
 const array:Pair=[original.value,Again.action(b)];
 const absent=Again.empty;
 return {values:[original.value,changed.value,saved(b),captured()],rows:[original.items,changed.items],tables:[original.table,changed.table],pair:[pair[0],array[1]],counts:[int64(Again.width),count,int64(Local.width)]};
}
`))
	}
	source.WriteString(`function result():int64{return Runint64(20,22).values[0];}`)
	return source.String()
}

const localClassAliasSyntax = `
type Outer=Tools;
class Tools{
 static readonly width:uint8=2;
 static Add(value:int64=7):int64{return value+1;}
 static Add(value:boolean):int64{return value?4:5;}
 static Touch(value:boolean):void{}
 static get action():(value:int64)=>int64{return Tools.Add;}
}
function Generic<T extends comparable>(value:T):T{
 type Local=Outer;type Pair=[Local["width"]]T;
 const xs:Pair=[value,value];Local.Add();return xs[0];
}
function Evaluate(x:int64):int64{
 type Local=Outer;type Again=Local;
 const first:(value:int64)=>int64=Local.Add;
 const second:(value:boolean)=>int64=Again["Add"];
 const arrow=(value:int64=Again.Add()):int64=>Local.Add(value);
 const escaped=():int64=>Again.Add();
 Local.Touch?.(true);Local["Add"](x);
 {type Local=int64;const n:Local=Local(x);}
 type Row=[Again.width]int64;const values:Row=[x,x];
 return first(x)+first()+second(x<0)+arrow()+escaped()+Local.action(x)+Generic(values[0]);
}
function result():int64{return Evaluate(5);}
`

func localClassAliasOracle(x int64) int64 {
	second := int64(5)
	if x < 0 {
		second = 4
	}
	return (x + 1) + 8 + second + 9 + 8 + (x + 1) + x
}

func localClassAliasLimit(count int) string {
	var source strings.Builder
	source.WriteString(`class A{static readonly width:int64=2;}function result():int64{`)
	for i := 0; i < count; i++ {
		fmt.Fprintf(&source, "type Local%d=A;", i)
	}
	fmt.Fprintf(&source, "type Row=[Local%d.width]int64;const xs:Row=[20,22];return xs[0]+xs[1];}", count-1)
	return source.String()
}
