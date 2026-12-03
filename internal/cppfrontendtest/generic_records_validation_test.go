package cppfrontendtest

import (
	"strings"
	"testing"
)

func genericRecordCompilerInputs() []compilerMemoryCase {
	cases := []compilerMemoryCase{
		{strings.ReplaceAll(genericRecordHelpers, "export ", "") + `function result():int64{return Pack(20,22).first;}`, false},
		{`function F<T extends integer>(p:{value:T}):{value:T}{let q=p;q.value++;return q;}function result():int64{return F({value:41}).value;}`, false},
		{`function F<T extends floating>(p:{value:T}):{value:T}{return p;}function result():int64{return F({value:float32(42.0)}).value==float32(42.0)?42:0;}`, false},
		{`function F<T extends ordered>(p:{value:T},other:{value:T}=p):{value:T}{return other;}function result():int64{return F({value:"owned\0text"}).value=="owned\0text"?42:0;}`, false},
	}
	for _, source := range []string{
		`function F<T>(p:{value:T}):T{return p.value;}`,
		`function F<T>(a:T):{value:T}{return {value:a};}`,
		`function F<T>(p:[2]{value:T}):T{return p[0].value;}`,
		`function F<T extends comparable>(p:{value:T,owner:Box<int64>}):T{return p.value;}`,
		`function F<T extends comparable>(p:{value:T,lookup:Map<string,Box<int64>>}):T{return p.value;}`,
		`function F<T extends comparable>(p:{value:T,run:(channel:Channel<int64>)=>int64}):T{return p.value;}`,
		`function F<T extends comparable>(p:{a:T,b:T}):T{return p.a;}function Run():int64{return F({a:1,b:true});}`,
		`function F<T extends comparable>(p:{a:T}):T{return p.a;}function Run():int64{return F({b:1});}`,
		`function F<T extends comparable>(p:{a:T}):T{return p.a;}function Run():int64{return F({a:1,b:2});}`,
		`function F<T extends comparable>(p:{a:T}):T{return p.a;}function Run():int64{return F(1);}`,
		`function F<T extends integer>(p:{a:T}):T{return p.a;}function Run():int64{return F({a:true});}`,
		`function F<T extends comparable>(p:{a:T}):T{return p.a;}function Run():int64{return F<boolean>({a:1})?1:0;}`,
		`function F<T extends comparable>(p:{a:T}):{b:T}{return p;}`,
		`function F<T extends comparable>(p:{a:T}):{a:T}{const q=p;q.a=p.a;return q;}`,
		`function F<T extends comparable>(p:{a:T}):{a:T}{p.missing=p.a;return p;}`,
		`function F<T>(a:T):boolean{const p={value:a};return p==p;}`,
		`function F<T extends comparable>(p:{value:T}):T{return p.value;}function Run():int64{const p={value:box(1)};return boxRead(F(p));}`,
		`function F<T extends number>(p:{a:T,b:T}):T{return p.a;}function Run():int64{return F({a:1,b:2.0});}`,
	} {
		cases = append(cases, compilerMemoryCase{source + `function result():int64{return 0;}`, true})
	}
	return cases
}

func testGenericRecordMemory(t *testing.T) {
	cases := genericRecordCompilerInputs()
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d compiler inputs: four accepted and %d normally rejected", len(cases), len(cases)-4)
}
