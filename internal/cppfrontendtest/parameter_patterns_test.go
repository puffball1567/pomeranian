package cppfrontendtest

import "testing"

const parameterPatternsSource = `type Point={x:int64;y:int64};
function Sum({x,y}:Point):int64{x+=1;return x+y;}
function Pair([first,,last]:[3]int64):int64{return first+last;}
function Default({x}:{x:int64}={x:7}):int64{return x;}
const Top=({point:{x},rows:[[a,b]]}:{point:Point;rows:[1][2]int64}):int64=>x+a+b;
function Recur({n}:{n:int64}):int64{if(n==0){return 0;}return n+Recur({n:n-1});}
function Call(fn:(p:Point)=>int64,p:Point):int64{return fn(p);}
function Evaluate(x:int64):int64{
 const p={x,y:x+1};const saved=3;
 const fn=({x,y}:Point):int64=>x+y;
 const captured=([a,b]:[2]int64):int64=>a+b+saved;
 const modify=({row}:{row:[2]int64}):int64=>{row[0]+=5;return row[0];};
 const empty=({}:{x:int64}):int64=>1;
 return Sum(p)+Pair([x,x+1,x+2])+Default()+Top({point:p,rows:[[x,x+1]]})+
 Call(fn,p)+captured([x,x+1])+modify({row:[x,x+1]})+empty({x})+Recur({n:3})+p.x;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendParameterPatternsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, parameterPatternsSource, func(x int64) int64 {
		type point struct{ x, y int64 }
		p := point{x, x + 1}
		sum := func(p point) int64 { x, y := p.x, p.y; x++; return x + y }
		pair := func(v [3]int64) int64 { return v[0] + v[2] }
		top := func(p point, rows [1][2]int64) int64 { return p.x + rows[0][0] + rows[0][1] }
		fn := func(p point) int64 { return p.x + p.y }
		saved := int64(3)
		captured := func(v [2]int64) int64 { return v[0] + v[1] + saved }
		modify := func(row [2]int64) int64 { row[0] += 5; return row[0] }
		var recur func(int64) int64
		recur = func(n int64) int64 {
			if n == 0 {
				return 0
			}
			return n + recur(n-1)
		}
		return sum(p) + pair([3]int64{x, x + 1, x + 2}) + 7 + top(p, [1][2]int64{{x, x + 1}}) + fn(p) + captured([2]int64{x, x + 1}) + modify([2]int64{x, x + 1}) + 1 + recur(3) + p.x
	})
}

func TestCPPFrontendParameterPatternsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, decl := range []string{
		`function Bad({x}:int64):int64{return x;}`,
		`function Bad([x]:{x:int64}):int64{return x;}`,
		`function Bad({x}:{y:int64}):int64{return 0;}`,
		`function Bad([x,y]:[1]int64):int64{return x;}`,
		`function Bad({x,x}:{x:int64}):int64{return x;}`,
		`function Bad({x}:{x:int64},x:int64):int64{return x;}`,
		`function Bad({x}:{x:int64}):int64{let x=1;return x;}`,
		`function Bad({x}:{x:int64},y:int64=x):int64{return y;}`,
		`function Bad({x=1}:{x:int64}):int64{return x;}`,
		`function Bad({...x,y}:{x:int64}):int64{return 0;}`,
		`function Bad({x}:{x:uint8}={x:256}):int64{return 0;}`,
		`function Bad({x}:{x:int64}={x:1},y:int64):int64{return y;}`,
	} {
		out, d, e := invoke(t, frontend, decl+`function result():int64{return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid parameter pattern: %s", decl)
		}
	}
}

func TestCPPFrontendParameterPatternsTraps(t *testing.T) {
	for _, source := range []string{
		`function Ignore({}:{x:int64}):int64{return 0;}function result():int64{return Ignore({x:1/0});}`,
		`function Ignore([]:[1]int64=[1/0]):int64{return 0;}function result():int64{return Ignore();}`,
	} {
		t.Run(source, func(t *testing.T) { checkCPPFrontendTrap(t, source) })
	}
}
