package cppfrontendtest

import "testing"

const functionCoalesceSource = `type Callback=(x:int64)=>int64;
function Inc(x:int64):int64{return x+1;}
function Double(x:int64):int64{return x*2;}
function Apply(f:Callback,x:int64):int64{return f(x);}
function Bad():Callback{let fail=1/0;return Inc;}
function Maybe(flag:boolean):Callback{return flag?Inc:null;}
function Evaluate(x:int64):int64{
 let f:Callback=Maybe(x<0)??Double;
 f??=Bad();let total=f(x);
 const inferred=null??Inc;total+=inferred(x);
 let empty:Callback=null;empty??=Double;total+=empty(x);
 const chain:Callback=null??null??Inc;total+=chain(x);
 let rows:[2][2]Callback=[[null,Inc],[Double,null]];
 let row=0;let column=0;rows[row][column]??=Double;
 rows[1][0]??=Bad();rows[1][1]??=Inc;
 for(const values of rows){for(const callback of values){total+=callback(x);}}
 const chosen=Inc??Bad();return total+chosen(x)+Apply(Inc??Bad(),x);
}
function result():int64{return Evaluate(5);}`

func TestCPPFrontendFunctionCoalesceDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, functionCoalesceSource, func(x int64) int64 {
		inc := func(x int64) int64 { return x + 1 }
		double := func(x int64) int64 { return x * 2 }
		var f func(int64) int64
		if x < 0 {
			f = inc
		}
		if f == nil {
			f = double
		}
		total := f(x) + inc(x) + double(x) + inc(x)
		for _, row := range [2][2]func(int64) int64{{double, inc}, {double, inc}} {
			for _, cb := range row {
				total += cb(x)
			}
		}
		return total + inc(x) + inc(x)
	})
}

func TestCPPFrontendFunctionCoalesceRejections(t *testing.T) {
	frontend := buildFrontend(t)
	prefix := `type Callback=(x:int64)=>int64;function F(x:int64):int64{return x;}function V():void{}`
	for _, body := range []string{
		`let x=1??2;`, `let x=true??false;`, `let x=F??V;`, `let x=null??null;`,
		`let x=F??1;`, `let x=null??1;`, `const f:Callback=null;f??=F;`,
		`let f:Callback=null;f??=V;`, `let a=[1];a[0]??=F;`,
		`const a:[1]Callback=[null];a[0]??=F;`, `let a:[1]Callback=[null];a[1]??=F;`,
		`let a:[1]Callback=[null];a[true]??=F;`, `let a:[1]Callback=[null];a[0]??=V;`,
	} {
		out, diagnostic, err := invoke(t, frontend, prefix+`function result():int64{`+body+`return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid coalescing accepted: %s", body)
		}
	}
}

func TestCPPFrontendFunctionCoalesceTraps(t *testing.T) {
	prefix := `type Callback=(x:int64)=>int64;function Bad():Callback{let fail=1/0;return null;}`
	for _, body := range []string{
		`let f:Callback=null??Bad();return 0;`,
		`let f:Callback=null;f??=Bad();return 0;`,
		`let a:[1]Callback=[null];a[0]??=Bad();return 0;`,
		`let a:[1]Callback=[null];let i=1;a[i]??=null;return 0;`,
	} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, prefix+`function result():int64{`+body+`}`) })
	}
}
