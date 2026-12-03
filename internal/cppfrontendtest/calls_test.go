package cppfrontendtest

import "testing"

const callsSource = `function Evaluate(x:int64):int64 {
 let n=x&15;
 Visit(n);Even(n);Sum(n);
 let i=0;
 for(Visit(0);i<n;Visit(i)){i++;if(i==2){continue;}}
 if(Even(n)){return x+Sum(n);}
 return x-Sum(n);
}
function Visit(n:int64):void {
 if(n==0){return;}
 Visit(n-1);
}
function Even(n:int64):boolean {if(n==0){return true;}return Odd(n-1);}
function Odd(n:int64):boolean {if(n==0){return false;}return Even(n-1);}
function Sum(n:int64):int64 {if(n==0){return 0;}return n+Sum(n-1);}
function result():int64{return Evaluate(5);}`

func visitOracle(n int64) {
	if n == 0 {
		return
	}
	visitOracle(n - 1)
}
func sumOracle(n int64) int64 {
	if n == 0 {
		return 0
	}
	return n + sumOracle(n-1)
}
func evenOracle(n int64) bool {
	if n == 0 {
		return true
	}
	return oddOracle(n - 1)
}
func oddOracle(n int64) bool {
	if n == 0 {
		return false
	}
	return evenOracle(n - 1)
}

func callsOracle(x int64) int64 {
	n := x & 15
	visitOracle(n)
	evenOracle(n)
	sumOracle(n)
	i := int64(0)
	for visitOracle(0); i < n; visitOracle(i) {
		i++
		if i == 2 {
			continue
		}
	}
	if evenOracle(n) {
		return x + sumOracle(n)
	}
	return x - sumOracle(n)
}

func TestCPPFrontendCallsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, callsSource, callsOracle)
}

func TestCPPFrontendCallsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function result():void{}`,
		`function result():int64{return;}`,
		`function result():int64{return 0;}function f():void{return 1;}`,
		`function result():int64{let x=f();return 0;}function f():void{}`,
		`function result():int64{f()==f();return 0;}function f():void{}`,
		`function result():boolean{return f()==f();}function f():void{}`,
		`function result():int64{if(f()){return 1;}return 0;}function f():void{}`,
		`function result():int64{return f()+1;}function f():void{}`,
		`function result():int64{g(f());return 0;}function f():void{}function g(x:int64):void{}`,
		`function result():int64{f(1);return 0;}function f():void{}`,
		`function result():int64{missing();return 0;}`,
		`function result():int64{let f=1;f();return 0;}`,
		`function result():int64{f();let f=1;return 0;}function f():void{}`,
		`function result():int64{return 0;}function f(x:void):void{}`,
		`function result():int64{return 0;}function f():void{let x:void=1;}`,
		`function result():int64{return 0;}function f():void{return;f();}`,
		`function result():int64{return 0;}function f():void{return f();}`,
		`function result():int64{f()+1;return 0;}function f():int64{return 1;}`,
		`function result():int64{for(;f();){break;}return 0;}function f():void{}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid call accepted: %s: %v", source, err)
		}
	}
}

func TestCPPFrontendCallsExecute(t *testing.T) {
	const helpers = `function Bad():int64{return 1/0;}function V():void{Bad();}function B():boolean{return Bad()==0;}function Use(x:int64):void{}`
	for _, body := range []string{
		`Bad();`, `V();`, `B();`, `Use(Bad());`,
		`for(V();false;){}`, `let i=0;for(;i<1;V()){i++;continue;}`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, "function result():int64{"+body+"return 0;}"+helpers) })
	}
}
