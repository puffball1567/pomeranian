package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const functionAliasesSource = `type Callback=Later;type Table=[2]Callback;
type Factory=(flag:boolean)=>Callback;type Sink=(x:int64)=>void;
type Later=(value:Count,)=>Count;type Count=int64;
function Inc(x:Count):Count{return x+1;}
function Twice(x:Count):Count{return x*2;}
function Choose(flag:boolean):Callback{return flag?Inc:Twice;}
function Ignore(x:Count):void{return;}
function Apply(f:Callback,x:Count):Count{return f(x);}
function Evaluate(x:Count):Count{
 const factory:Factory=Choose;let table:Table=[Inc,Twice];
 let copy:Table=table;copy[0]=factory(x<0);
 const sink:Sink=Ignore;sink(x);
 let total=Apply(copy[0],x);for(const f of table){total+=f(x);}
 return total;
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendFunctionAliasesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, functionAliasesSource, func(x int64) int64 {
		selected := x * 2
		if x < 0 {
			selected = x + 1
		}
		return selected + (x + 1) + x*2
	})
}

func TestCPPFrontendFunctionAliasRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`type F=(x:F)=>int64;`,
		`type F=()=>F;`,
		`type F=(x:A)=>int64;type A=[0]F;`,
		`type F=(x:A)=>B;type A=int64;type B=F;`,
		`type F=(x:Missing)=>int64;`,
		`type F=()=>Missing;`,
		`type F=(x:void)=>int64;`,
		`type F=()=>[2]void;`,
		`type F=(x:int64) int64;`,
		`type F=(int64)=>int64;`,
		`type F=()=>int64;function Bad(x:F):int64{return x(true);}`,
		`type F=(x:int64)=>int64;function Bad(x:boolean):int64{return 1;}function Use():int64{const f:F=Bad;return 0;}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid function alias accepted: %s: %v", source, err)
		}
	}
}

func TestCPPFrontendFunctionAliasLimits(t *testing.T) {
	frontend := buildFrontend(t)
	source := `type A0=(x:int64)=>int64;`
	for i := 1; i <= 1000; i++ {
		source += fmt.Sprintf("type A%d=A%d;", i, i-1)
	}
	source += `function F(x:int64):int64{return x;}function result():int64{const f:A1000=F;return f(3);}`
	if _, diagnostic, err := invoke(t, frontend, source); err != nil {
		t.Fatalf("long alias chain rejected: %s", diagnostic)
	}
	cases := []struct{ source, diagnostic string }{
		{`type F=` + strings.Repeat("()=>", 34) + `int64;`, "type nesting limit exceeded"},
		{`type F=(` + strings.Repeat("x:int64,", 65) + `)=>int64;`, "function type parameter limit exceeded"},
		{`type F=` + strings.Repeat("()=>", 24) + `int64;`, "function type encoding limit exceeded"},
	}
	expanded := `type A0=()=>int64;`
	for i := 1; i <= 24; i++ {
		expanded += fmt.Sprintf("type A%d=()=>A%d;", i, i-1)
	}
	cases = append(cases, struct{ source, diagnostic string }{expanded, "function type encoding limit exceeded"})
	for _, tc := range cases {
		out, diagnostic, err := invoke(t, frontend, tc.source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
			t.Fatalf("expected %s, got %v: %s", tc.diagnostic, err, diagnostic)
		}
	}
}
