package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayRestSource = `function Sum([first,...tail]:[3]int64):int64{return first+tail[0]+tail[1];}
function Evaluate(x:int64):int64{
 let source=[x,x+1,x+2];let [head,...tail]=source;
 tail[0]+=7;source[2]+=9;
 [head,...tail]=[tail[1],head,tail[0]];
 const {rows:[,...rows]}={rows:[[x,x+1],[x+2,x+3]]};
 let total=0;for(const [first,...rest] of [[x,x+1,x+2],[x+3,x+4,x+5]]){total+=first+rest[0]+rest[1];}
 const [...empty]:[0]int64=[];const [,...last]=[x];
 const [...small]:[2]uint8=[7,9];
 const [...callbacks]=[(v:int64):int64=>v+2];
 const [...records]=[{value:x}];
 const arrow=([a,...b]:[2]int64):int64=>a+b[0];
 return head+tail[0]+tail[1]+source[2]+rows[0][1]+total+Sum([x,x+1,x+2])+len(empty)+len(last)+int64(small[1])+callbacks[0](x)+records[0].value+arrow([x,x+1]);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayRestDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayRestSource, func(x int64) int64 {
		source := [3]int64{x, x + 1, x + 2}
		head, tail := source[0], [2]int64{source[1], source[2]}
		tail[0] += 7
		source[2] += 9
		head, tail = tail[1], [2]int64{head, tail[0]}
		rows := [1][2]int64{{x + 2, x + 3}}
		var total int64
		for _, row := range [2][3]int64{{x, x + 1, x + 2}, {x + 3, x + 4, x + 5}} {
			total += row[0] + row[1] + row[2]
		}
		sum := func(row [3]int64) int64 { return row[0] + row[1] + row[2] }
		arrow := func(row [2]int64) int64 { return row[0] + row[1] }
		return head + tail[0] + tail[1] + source[2] + rows[0][1] + total + sum([3]int64{x, x + 1, x + 2}) + 9 + (x + 2) + x + arrow([2]int64{x, x + 1})
	})
}

func TestCPPFrontendArrayRestRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let [...tail,]=[1];`, `let [...tail,head]=[1,2];`, `let [...a,...b]=[1];`,
		`let [...[a]]=[1];`, `let [...tail]=1;`, `let [a,b,...tail]=[1];`,
		`let [a,...a]=[1,2];`, `const [...tail]=[1];tail[0]=2;`,
		`let tail:[1]int64=[0];[...tail]=[1,2];`, `let tail:[1]bool=[true];[...tail]=[1];`,
		`let [...tail]=[];`, `let { ...rest }=1;`,
		`for(const [i,...rest] of [[1]].entries()){}`,
	} {
		out, d, e := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid rest accepted: %s", body)
		}
	}
}

func TestCPPFrontendArrayRestSingleEvaluation(t *testing.T) {
	frontend := buildFrontend(t)
	out, d, e := invoke(t, frontend, `function Values():[3]int64{return [1,2,3];}function result():int64{const [a,...b]=Values();return a+b[0]+b[1];}`)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	if strings.Count(string(out), `"op":"call"`) != 1 || strings.Contains(string(out), "array-rest") {
		t.Fatal("rest must lower through a single snapshot")
	}
}

func TestCPPFrontendArrayRestTraps(t *testing.T) {
	for _, body := range []string{`const [,...tail]=[1/0,2];`, `const [...tail]=[1,1/0];`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
