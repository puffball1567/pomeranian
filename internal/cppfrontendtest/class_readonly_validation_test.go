package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

var classReadonlyRejections = []struct{ source, diagnostic string }{
	{`class A{readonly n:int64;}function result():int64{let a=new A(1);a.n=2;return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}function result():int64{let a=new A(1);a["n"]++;return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}function result():int64{let a=new A(1);a.n+=2;return 0;}`, "readonly class field"},
	{`class A{readonly text:string;}function result():int64{let a=new A("x");a.text+="y";return 0;}`, "readonly class field"},
	{`class A{readonly rows:[2]int64;}function result():int64{let a=new A([1,2]);a.rows[0]=3;return 0;}`, "readonly class field"},
	{`class A{readonly info:{n:int64};}function result():int64{let a=new A({n:1});a.info.n++;return 0;}`, "readonly class field"},
	{`class Leaf{n:int64;}class A{readonly leaf:Leaf;}function result():int64{let a=new A(new Leaf(1));a.leaf.n=2;return 0;}`, "readonly class field"},
	{`class Leaf{readonly n:int64;}class A{leaf:Leaf;}function result():int64{let a=new A(new Leaf(1));a.leaf.n=2;return 0;}`, "readonly class field"},
	{`class Leaf{readonly n:int64;}function result():int64{let a:[2]Leaf=[new Leaf(1),new Leaf(2)];a[0].n=3;return 0;}`, "readonly class field"},
	{`class Leaf{readonly n:int64;}class A{rows:[2]Leaf;}function result():int64{let a=new A([new Leaf(1),new Leaf(2)]);a.rows[0].n++;return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}type Alias=A;function result():int64{let a:Alias=new Alias(1);a.n=2;return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}function Update(a:A):A{a.n=2;return a;}function result():int64{return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}function Make():A{return new A(1);}function result():int64{let a=Make();a.n=2;return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}function result():int64{let a=new A(1);[a.n]=[2];return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}function result():int64{let a=new A(1);({n:a.n}={n:2});return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;}function result():int64{let a=new A(1);for(let i=0;i<1;a.n++){i++;}return 0;}`, "readonly class field"},
	{`class A{readonly n:int64;constructor(){return;}}function result():int64{return 0;}`, "initialization"},
	{`class A{readonly n:int64;constructor(){this.n=this.n+1;}}function result():int64{return 0;}`, "initialization"},
	{`class A{readonly n:int64;readonly n:int64;}function result():int64{return 0;}`, "duplicate"},
	{`class A{readonly n:int64;get n():int64{return 1;}}function result():int64{return 0;}`, "conflicts"},
	{`class A{readonly n:int64;Read():int64{this.n++;return this.n;}}function result():int64{return 0;}`, "mutable"},
	{`class A{readonly Read():int64{return 1;}}function result():int64{return 0;}`, "expected"},
	{`class A{readonly readonly n:int64;}function result():int64{return 0;}`, "expected"},
	{`class A{readonly n:int64;}function result():int64{const mutate=(a:A):int64=>{a.n=2;return 0;};return mutate(new A(1));}`, "readonly class field"},
}

func TestCPPFrontendClassReadonlyRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, tc := range classReadonlyRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, tc.source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("readonly rejection: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendClassReadonlyCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classReadonlySource}, {source: classReadonlySyntaxSource}}
	for _, tc := range classReadonlyRejections {
		cases = append(cases, compilerMemoryCase{source: tc.source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
