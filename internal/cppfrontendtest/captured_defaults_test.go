package cppfrontendtest

import "testing"

const capturedDefaultsSource = `function Crash():int64{return 1/0;}
function Seven():int64{return 7;}
function Evaluate(x:int64):int64{
 const base=x;const offset=3;const values=[x,x+1];const suffix="!";const factory=Seven;
 const add=(a:int64=base,b:int64=a+offset):int64=>a+b+base;
 let total=add()+add(4)+add(4,5);
 {const base=99;const offset=100;total+=add();}
 total+=((a:int64=base):int64=>a+offset)();
 const row=(a:[2]int64=values):int64=>a[0]+a[1]+offset;
 total+=row()+row([1,2]);
 const text=(s:string=suffix):string=>s+suffix;
 total+=len(text())+len(text("abc"));
 const fromFactory=(a:int64=factory()):int64=>a+base;total+=fromFactory();
 const safe=(a:int64=Crash()):int64=>a+base;total+=safe(8);
 const consume=(a:int64=base):void=>int64(a);consume();consume(9);
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendCapturedDefaultsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, capturedDefaultsSource, func(x int64) int64 {
		add := func(a, b int64) int64 { return a + b + x }
		return add(x, x+3) + add(4, 7) + add(4, 5) + add(x, x+3) + (x + 3) + (x + (x + 1) + 3) + (1 + 2 + 3) + 2 + 4 + (7 + x) + (8 + x)
	})
}

func TestCPPFrontendCapturedDefaultsRejections(t *testing.T) {
	for _, body := range []string{
		`let n=1;const f=(v:int64=n):int64=>v;f();`,
		`const f=(v:int64=n):int64=>v;const n=1;f();`,
		`const n=1;let f=(v:int64=n):int64=>v;f();`,
		`const n=1;const f=(v:int64=n):int64=>v;let copy=f;`,
		`const n=1;const f=(v:int64=n):int64=>v;const a=[f];`,
		`const n=1;const f=(v:int64=n):int64=>v;f(1,2);`,
		`const n="x";const f=(v:int64=n):int64=>v;f();`,
		`const n=1;const f=(v:int64=n):int64=>{n=2;return v;};f();`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendCapturedDefaultsTraps(t *testing.T) {
	for _, body := range []string{
		`const base=1;const f=(v:int64=Crash()+base):int64=>v;f();`,
		`const base=1;((v:int64=Crash()+base):int64=>v)();`,
		`const values=[1];const index=1;const f=(v:int64=values[index]):int64=>v;f();`,
	} {
		checkCPPFrontendTrap(t, `function Crash():int64{return 1/0;}function result():int64{`+body+`return 0;}`)
	}
}
