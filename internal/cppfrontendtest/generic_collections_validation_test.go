package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func genericCollectionCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{genericCollectionFiles()}
	for _, source := range []string{
		`function Last<T extends comparable>(a:T,v:T):T{return v;}function F<T extends comparable>(xs:Array<T>,seed:T):T{return reduce(xs,Last<T>,seed);}function result():int64{const xs:Array<int64>=[1,42];return F(xs,0);}`,
		`function Step<T extends comparable>(a:{value:T},v:T):{value:T}{return {value:v};}function F<T extends comparable>(xs:Array<T>,seed:T):{value:T}{return reduce(xs,Step<T>,{value:seed});}function result():int64{const xs:Array<int64>=[42];return F(xs,0).value;}`,
		`function Step<T extends comparable>(a:Array<T>,v:T):Array<T>{return append(a,v);}function F<T extends comparable>(xs:Array<T>):Array<T>{const seed:Array<T>=[];return reduceRight(xs,Step<T>,seed);}function result():int64{const xs:Array<int64>=[42];return arrayRead(F(xs),0).value;}`,
		`function Id<T>(v:T):T{return v;}function F<T extends integer>(xs:Array<T>):Array<T>{return toSortedBy(xs,Id<T>);}function result():int64{const xs:Array<int64>=[42,0];return arrayRead(F(xs),1).value;}`,
		`function Compare<T extends signedInteger>(a:T,b:T):T{return a<b?T(-1):(a>b?T(1):T(0));}function F<T extends signedInteger>(xs:Array<T>):Array<T>{return toSorted(xs,Compare<T>);}function result():int64{const xs:Array<int64>=[42,0];return arrayRead(F(xs),1).value;}`,
		`function Compare<T extends signedInteger>(a:T,b:T):T{return a<b?T(-1):(a>b?T(1):T(0));}function F<T extends signedInteger>(xs:[2]T):[2]T{return toSorted(xs,Compare<T>);}function result():int64{return F([42,0])[1];}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function Last<T>(a:T,v:T):T{return v;}function F<T>(xs:Array<T>,seed:T):T{return reduce(xs,Last<T>,seed);}`,
		`function Last<T extends comparable>(a:T,v:T):T{return v;}function F<T extends comparable>(xs:Array<T>,callback:(a:T,v:T)=>T,seed:T):T{return reduce(xs,callback,seed);}`,
		`function Last<T extends comparable>(a:T,v:T):T{return v;}function F<T extends comparable>(xs:Array<T>,callback:(a:T,v:T)=>T,seed:T):T{return reduce(xs,callback??null,seed);}`,
		`function Last<T extends comparable>(a:T,v:T):T{return v;}function F<T extends comparable>(xs:Array<T>):T{return reduce(xs,Last<T>,true);}`,
		`function Step<T extends comparable>(a:T,v:boolean):T{return a;}function F<T extends comparable>(xs:Array<T>,seed:T):T{return reduce(xs,Step<T>,seed);}`,
		`function Step<T extends comparable>(a:T,v:T,i:uint32):T{return v;}function F<T extends comparable>(xs:Array<T>,seed:T):T{return reduce(xs,Step<T>,seed);}`,
		`function Id<T>(v:T):T{return v;}function F<T extends comparable>(xs:Array<T>):Array<T>{return toSortedBy(xs,Id<T>);}`,
		`function Id<T>(v:T):T{return v;}function F<T extends number>(xs:Array<T>):Array<T>{return toSortedBy(xs,Id<T>);}`,
		`function Compare<T extends integer>(a:T,b:T):T{return a;}function F<T extends integer>(xs:Array<T>):Array<T>{return toSorted(xs,Compare<T>);}`,
		`function Compare<T extends unsignedInteger>(a:T,b:T):T{return a;}function F<T extends unsignedInteger>(xs:[2]T):[2]T{return toSorted(xs,Compare<T>);}`,
		`function Compare<T extends floating>(a:T,b:T):T{return a;}function F<T extends floating>(xs:Array<T>):Array<T>{return toSorted(xs,Compare<T>);}`,
		`function Compare<T extends comparable>(a:T,b:T):boolean{return true;}function F<T extends comparable>(xs:Array<T>):Array<T>{return toSorted(xs,Compare<T>);}`,
		`function Step<T extends comparable>(a:{value:T},v:T):{value:T}{return {value:v};}function F<T extends comparable>(xs:Array<T>,seed:T):{value:T}{return reduce(xs,Step<T>,{other:seed});}`,
		`function Step<T extends comparable>(a:Box<int64>,v:T):Box<int64>{return a;}function F<T extends comparable>(xs:Array<T>,seed:Box<int64>):Box<int64>{return reduce(xs,Step<T>,seed);}`,
		`function Id<T>(v:T):T{return v;}function F<T extends comparable>(xs:Array<T>):Array<Array<T>>{return map(xs,Id<Array<T>>);}`,
		`function Step<T extends comparable>(a:T,v:T):T{return v;}function F<T extends comparable>(xs:Array<T>,seed:T):T{return reduceRight(xs,Step<T>,[seed]);}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}
func testGenericCollectionMemory(t *testing.T) {
	cases := genericCollectionCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: seven accepted and %d normally rejected", len(cases), len(cases)-7)
}
