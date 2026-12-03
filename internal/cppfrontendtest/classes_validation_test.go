package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

var classRejections = []string{
	`class A{x:int64;}class B{x:int64;}function result():int64{const a:A=new B(1);return a.x;}`,
	`class A{x:int64;}function result():int64{const a:A={x:1};return a.x;}`,
	`class A{x:int64;}function result():int64{const a:{x:int64}=new A(1);return a.x;}`,
	`class A{x:int64;}class B{x:int64;}function Read(a:A):int64{return a.x;}function result():int64{return Read(new B(1));}`,
	`class A{x:int64;}class B{x:int64;}function Read(a:A):A{return new B(a.x);}function result():int64{return Read(new A(1)).x;}`,
	`class A{x:int64;}class B{x:int64;}function result():int64{return new A(1)==new B(1)?1:0;}`,
	`class A{x:int64;}class B{x:int64;}function result():int64{const a:[2]A=[new A(1),new B(2)];return a[0].x;}`,
	`class A{x:int64;}class B{x:int64;}function Read(a:A):int64{return a.x;}function result():int64{const f:(a:B)=>int64=Read;return f(new B(1));}`,
	`class A{x:int64;Change():void{this.x=9;}}function result():int64{return new A(1).x;}`,
	`class A{x:int64;Change():void{this=new A(9);}}function result():int64{return new A(1).x;}`,
	`class A{x:int64;}function result():int64{const a=new A(1);a.x=2;return a.x;}`,
	`class A{x:int64;}function result():int64{return new A().x;}`,
	`class A{x:int64;}function result():int64{return new A(1,2).x;}`,
	`class A{x:int64;}function result():int64{return new A("bad").x;}`,
	`class A{x:int64="bad";}function result():int64{return new A().x;}`,
	`class A{x:int64=1;y:int64;}function result():int64{return new A(1,2).x;}`,
	`function result():int64{return new Missing(1).x;}`,
	`type A={x:int64};function result():int64{return new A(1).x;}`,
	`class A{x:A;}function result():int64{return 0;}`,
	`class A{x:B;}class B{x:A;}function result():int64{return 0;}`,
	`class A{x:int64;x:int64;}function result():int64{return 0;}`,
	`class A{x:int64;x():int64{return 0;}}function result():int64{return 0;}`,
	`class A{}class A{}function result():int64{return 0;}`,
	`class A{}type A=int64;function result():int64{return 0;}`,
	`class A extends B{}function result():int64{return 0;}`,
	`class A{x:int64;constructor(x:int64){}}function result():int64{return 0;}`,
	`class A{private x:int64;}function result():int64{return 0;}`,
	`class A{this:int64;}function result():int64{return 0;}`,
	`class A{x:Missing;}function result():int64{return 0;}`,
	`class A{x:int64=;}function result():int64{return 0;}`,
	`class A{x:int64`,
	`class A{x:int64;Read():int64{return this.x;`,
}

func TestCPPFrontendClassesRejections(t *testing.T) {
	binary := buildFrontend(t)
	for i, source := range classRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, binary, source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("class rejection must be a normal diagnostic: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendClassesLimits(t *testing.T) {
	fields := func(count int) string {
		var b strings.Builder
		b.WriteString("class A{")
		for i := 0; i < count; i++ {
			fmt.Fprintf(&b, "f%d:int64;", i)
		}
		b.WriteString("}function result():int64{return 0;}")
		return b.String()
	}
	classes := func(count int) string {
		var b strings.Builder
		for i := 0; i < count; i++ {
			fmt.Fprintf(&b, "class A%d{}", i)
		}
		b.WriteString("function result():int64{return 0;}")
		return b.String()
	}
	for _, tc := range []struct {
		source string
		valid  bool
	}{{fields(64), true}, {fields(65), false}, {classes(64), true}, {classes(65), false}, {`class A{data:[4096]int64;}function result():int64{return 0;}`, true}, {`class A{data:[4096]int64;extra:boolean;}function result():int64{return 0;}`, false}} {
		out, d, err := invoke(t, buildFrontend(t), tc.source)
		if tc.valid {
			if err != nil || len(out) == 0 {
				t.Fatalf("class limit accepted case: %v %s", err, d)
			}
		} else {
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || d == "" {
				t.Fatalf("class limit rejection: %v %s", err, d)
			}
		}
	}
}

func TestCPPFrontendClassesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classesSource}}
	for _, test := range classSyntaxCases {
		cases = append(cases, compilerMemoryCase{source: test.source})
	}
	for _, source := range classRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
