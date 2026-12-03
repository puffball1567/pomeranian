package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var constructorRejections = []string{
	`class A{x:int64;constructor(){}}function result():int64{return 0;}`,
	`class A{x:int64;y:int64;constructor(){this.x=this.y;this.y=1;}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){this.x+=1;}}function result():int64{return 0;}`,
	`class A{rows:[2]int64;constructor(){this.rows[0]=1;}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(n:int64){if(n>0){this.x=n;}}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(n:int64){while(n>0){this.x=n;n--;}}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){return;this.x=1;}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){this.x=1;return 1;}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){this.x="bad";}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){this.missing=1;}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){this.x=1;this=new A();}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){const this=1;this.x=1;}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(){this.Read();this.x=1;}Read():int64{return this.x;}}function result():int64{return 0;}`,
	`class A{x:int64;y:int64=this.x;constructor(){this.x=1;}}function result():int64{return 0;}`,
	`class A{constructor(){}constructor(){}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(this:int64){this.x=1;}}function result():int64{return 0;}`,
	`class A{x:int64;constructor(x:int64){this.x=x;}}function result():int64{return new A().x;}`,
	`class A{x:int64;constructor(x:int64=1,y:int64){this.x=x;}}function result():int64{return 0;}`,
	`class A{x:int64;Read():int64{return this.x;}}function result():int64{return Read(new A(1));}`,
}

func TestCPPFrontendClassConstructorsRejections(t *testing.T) {
	for i, source := range constructorRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, buildFrontend(t), source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid constructor must return a diagnostic: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendClassConstructorsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classConstructorsSource}, {source: constructorDefaultsSource}}
	for _, source := range constructorRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
