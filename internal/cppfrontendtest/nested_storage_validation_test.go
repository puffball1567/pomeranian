package cppfrontendtest

import (
	"strings"
	"testing"
)

func nestedStorageCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{{strings.ReplaceAll(nestedStorageHelpers(), "export ", "") + `function result():int64{return Project(Make(42,[],Identity));}`, false}}
	for _, source := range []string{
		`function result():int64{const rows:Array<Array<int64>>=[[20,22],[]];return arrayRead(arrayRead(rows,0).value,1).value;}`,
		`function Id(v:int64):int64{return v;}function result():int64{const fs:Array<(v:int64)=>int64>=[Id,null];return (arrayRead(fs,1).value??Id)(42);}`,
		`function Row<T extends comparable>(v:T):Array<T>{return [v];}function F<T extends comparable>(xs:Array<T>):Array<Array<T>>{return map(xs,Row<T>);}function result():int64{const xs:Array<int64>=[42];return len(F(xs));}`,
		`function Noop():void{}function result():int64{const fs:Array<()=>void>=[null,Noop];(arrayRead(fs,0).value??Noop)();return 42;}`,
		`function F<T extends comparable,U=Array<{items:Array<T>,value:T}>>(v:T,p:U):U{return p;}function result():int64{const xs:Array<{items:Array<int64>,value:int64}>=[{items:[42],value:42}];return len(F<int64>(42,xs));}`,
	} {
		cases = append(cases, compilerMemoryCase{source, false})
	}
	for _, source := range []string{
		`function F<T>(xs:Array<Array<T>>):int64{return len(xs);}`,
		`function F<T>(xs:Array<(v:T)=>T>):int64{return len(xs);}`,
		`function F<T extends comparable>(xs:Array<Array<T>>,v:Array<T>):boolean{return includes(xs,v);}`,
		`function F<T extends comparable>(xs:Array<(v:T)=>T>,v:(v:T)=>T):int64{return indexOf(xs,v);}`,
		`function F<T extends comparable>(xs:Array<{items:Array<T>,value:T}>,v:{items:Array<T>,value:T}):int64{return lastIndexOf(xs,v);}`,
		`function F<T>(xs:Array<T>,v:T):boolean{return includes(xs,v);}`,
		`function F(xs:Array<Array<Box<int64>>>):int64{return len(xs);}`,
		`function F(xs:Array<()=>Channel<int64>>):int64{return len(xs);}`,
		`function F(xs:Array<{items:Array<Map<string,Box<int64>>>}>):int64{return len(xs);}`,
		`function F(xs:Array<{owner:Box<int64>}>):int64{return len(xs);}`,
		`function F<T extends comparable>(xs:Array<Array<T>>):Array<Array<T>>{return toSorted(xs);}`,
		`function Key(xs:Array<int64>):float64{return 0.0;}function F(xs:Array<Array<int64>>):Array<Array<int64>>{return toSortedBy(xs,Key);}`,
		`function F<T extends comparable>(xs:Array<Array<T>>):Array<Array<T>>{return arrayWrite(xs,0,true).value;}`,
		`function F<T extends comparable>(xs:Array<Array<T>>):Array<Array<T>>{return append(xs,true);}`,
		`function Id(xs:Array<int64>):Array<int64>{return xs;}function F(xs:Array<Array<int64>>,cb:(xs:Array<int64>)=>Array<int64>):Array<Array<int64>>{return map(xs,cb);}`,
		`function F<T extends comparable>(xs:Array<Array<T>>):boolean{return xs==xs;}`,
		`function F<T extends comparable,U extends comparable=Array<Array<T>>>(v:T):T{return v;}`,
		`function F<T>(xs:Array<{items:Array<T>,value:T}>):int64{return len(xs);}`,
	} {
		cases = append(cases, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return cases
}
func testNestedStorageMemory(t *testing.T) {
	cases := nestedStorageCompilerInputs()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d compiler inputs: six accepted, eighteen normally rejected", len(cases))
}
