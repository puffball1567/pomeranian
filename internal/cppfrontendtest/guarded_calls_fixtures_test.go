package cppfrontendtest

import (
	"fmt"
	"math/rand"
	"strings"
)

const guardedCallsCore = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Hit(n:int64):void{Mark(n);}
function Num(n:int64):int64{return Mark(n);}
function Text(n:int64):string{Mark(n);return "owned\0🐱-012345678901234567890"+formatInteger(n);}
function Numbers(n:int64):Array<string>{Mark(n);return ["owned\0🐱-012345678901234567890",formatInteger(n)];}
function Condition(flag:boolean,tag:int64):boolean{Mark(tag);return flag;}
`

func guardedCallsSource() string {
	var out strings.Builder
	out.WriteString(guardedCallsCore)
	out.WriteString(`
function Ternary(x:int64,a:boolean,b:boolean):uint64{Reset();Condition(a,1)?Hit(2):Hit(3);return Trace();}
function Logical(x:int64,a:boolean,b:boolean):uint64{Reset();Condition(a,1)&&Hit(2);Condition(b,3)||Hit(4);return Trace();}
function Nested(x:int64,a:boolean,b:boolean):uint64{Reset();Condition(a,1)?(Condition(b,2)?Hit(3):Numbers(4)):(Condition(b,5)&&Text(6));return Trace();}
function Chain(x:int64,a:boolean,b:boolean):uint64{Reset();a&&Condition(b,1)&&Hit(2);!a||Condition(b,3)||Text(4);return Trace();}
const ModuleGuard=(a:boolean,b:boolean):void=>a?Hit(1):(b&&Numbers(2));
function Arrows(x:int64,a:boolean,b:boolean):uint64{
 Reset();ModuleGuard(a,b);const chosen=a;const tag=5;
 const local=(flag:boolean):void=>flag?Text(tag):Numbers(tag+1);local(chosen);
 ((flag:boolean):void=>flag&&Hit(9))(b);
 forEach([x,-x],(v:int64):void=>v>=0?Hit(7):Numbers(8));return Trace();
}
function Prefixes(x:int64,a:boolean,b:boolean):uint64{
 Reset();const flags=[a,b];const status={ready:a};
 const zero=0;flags[((i:int64):int64=>i+zero)(0)]?Hit(1):Hit(2);x+1>0&&Hit(3);(-x)>0?Hit(4):Hit(5);
 int64(x)>0?Hit(6):Numbers(7);!flags[1]&&Hit(8);status.ready||Hit(9);return Trace();
}
function Actions(x:int64,a:boolean,b:boolean):uint64{
 Reset();for(let i=0;i<3;i++,(i%2==0?Hit(1):Hit(2)),(b&&Numbers(3))){if(i==1){continue;}if(a&&i==2){break;}Hit(4);}
 if((a?Hit(5):Hit(6));b){Hit(7);}
 switch((b&&Hit(8));a){case true:Hit(9);break;default:Hit(1);}
 return Trace();
}
function Newlines(x:int64,a:boolean,b:boolean):uint64{
 Reset()
 a &&
 Hit(1)
 b ?
 Hit(2) :
 Numbers(3)
 return Trace()
}
function Ignore<T extends comparable>(value:T):void{Hit(2);}
function Generic<T extends comparable>(flag:boolean,value:T):void{flag&&Hit(1);flag?Ignore(value):Ignore(value);}
function result():int64{return 0;}
`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&out, "function Generic%s(seed:uint64,flag:boolean):uint64{Reset();const payload:%s=%s;Generic(flag,payload);return Trace();}\n", f.name, f.name, f.items[0])
	}
	return out.String()
}

type guardedCallInput struct {
	x    int64
	a, b bool
}

func guardedCallInputs() []guardedCallInput {
	seen := map[guardedCallInput]bool{}
	var rows []guardedCallInput
	add := func(row guardedCallInput) {
		if !seen[row] {
			seen[row] = true
			rows = append(rows, row)
		}
	}
	for _, x := range []int64{-1 << 63, 1<<63 - 1, -32769, -129, -128, -2, -1, 0, 1, 2, 127, 128, 32767, 1 << 31} {
		for _, a := range []bool{false, true} {
			for _, b := range []bool{false, true} {
				add(guardedCallInput{x, a, b})
			}
		}
	}
	rng := rand.New(rand.NewSource(713592))
	for len(rows) < 1024 {
		add(guardedCallInput{int64(rng.Uint64()), rng.Intn(2) != 0, rng.Intn(2) != 0})
	}
	return rows
}

// Explicit Go branches model the statement forms; no source parser, generated
// KIR or target control-flow interpreter is used by the reference.
func guardedCallExpected(row guardedCallInput) []uint64 {
	var result []uint64
	var trace uint64
	hit := func(n uint64) { trace = trace*10 + n }
	condition := func(flag bool, n uint64) bool { hit(n); return flag }
	if condition(row.a, 1) {
		hit(2)
	} else {
		hit(3)
	}
	result = append(result, trace)
	trace = 0
	if condition(row.a, 1) {
		hit(2)
	}
	if !condition(row.b, 3) {
		hit(4)
	}
	result = append(result, trace)
	trace = 0
	if condition(row.a, 1) {
		if condition(row.b, 2) {
			hit(3)
		} else {
			hit(4)
		}
	} else if condition(row.b, 5) {
		hit(6)
	}
	result = append(result, trace)
	trace = 0
	if row.a && condition(row.b, 1) {
		hit(2)
	}
	if !(!row.a || condition(row.b, 3)) {
		hit(4)
	}
	result = append(result, trace)
	trace = 0
	if row.a {
		hit(1)
	} else if row.b {
		hit(2)
	}
	if row.a {
		hit(5)
	} else {
		hit(6)
	}
	if row.b {
		hit(9)
	}
	for _, v := range []int64{row.x, -row.x} {
		if v >= 0 {
			hit(7)
		} else {
			hit(8)
		}
	}
	result = append(result, trace)
	trace = 0
	if row.a {
		hit(1)
	} else {
		hit(2)
	}
	if row.x+1 > 0 {
		hit(3)
	}
	if -row.x > 0 {
		hit(4)
	} else {
		hit(5)
	}
	if row.x > 0 {
		hit(6)
	} else {
		hit(7)
	}
	if !row.b {
		hit(8)
	}
	if !row.a {
		hit(9)
	}
	result = append(result, trace)
	trace = 0
	for i := 0; i < 3; {
		if i != 1 {
			if row.a && i == 2 {
				break
			}
			hit(4)
		}
		i++
		if i%2 == 0 {
			hit(1)
		} else {
			hit(2)
		}
		if row.b {
			hit(3)
		}
	}
	if row.a {
		hit(5)
	} else {
		hit(6)
	}
	if row.b {
		hit(7)
	}
	if row.b {
		hit(8)
	}
	if row.a {
		hit(9)
	} else {
		hit(1)
	}
	result = append(result, trace)
	trace = 0
	if row.a {
		hit(1)
	}
	if row.b {
		hit(2)
	} else {
		hit(3)
	}
	result = append(result, trace)
	for range collectionFixtures() {
		trace = 0
		if row.a {
			hit(1)
		}
		hit(2)
		result = append(result, trace)
	}
	return result
}
