package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringUpdatesSource = `function Evaluate(x:int64):int64{
 const b:[2]uint8=[uint8(x),255];const text=stringFromBytes(b);
 let a=[text,"suffix"];const saved=a;a[0]+=a[0];a[1]+="\0";
 let record={rows:[{name:text}],tail:"!"};const original=record;
 record.rows[0].name+=record.tail;record.tail+=record.rows[0].name;
 let grid=[[text]];grid[0][0]+="?";
 assert(saved[0]==text);assert(original.rows[0].name==text);assert(original.tail=="!");
 let result=a[0]+a[1]+record.rows[0].name+record.tail+grid[0][0];
 let total=len(result);for(let i=0;i<len(result);i++){total+=int64(result[i]);}return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringUpdatesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringUpdatesSource, func(x int64) int64 {
		text := string([]byte{byte(x), 255})
		a := [2]string{text, "suffix"}
		a[0] += a[0]
		a[1] += "\x00"
		name, tail := text, "!"
		name += tail
		tail += name
		result := a[0] + a[1] + name + tail + text + "?"
		total := int64(len(result))
		for i := 0; i < len(result); i++ {
			total += int64(result[i])
		}
		return total
	})
}

func TestCPPFrontendStringUpdatesSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Index():int64{return 0;}function Text():string{return "!";}function result():int64{let a=["x"];let r={rows:[{s:"x"}]};a[Index()]+=Text();r.rows[Index()].s+=Text();return len(a[0])+len(r.rows[0].s);}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 4 {
		t.Fatalf("duplicated update operands: %v %s", e, d)
	}
}

func TestCPPFrontendStringUpdatesRejections(t *testing.T) {
	for _, body := range []string{`const a=["x"];a[0]+="!";`, `const r={s:"x"};r.s+="!";`, `let a=["x"];a[0]+=1;`, `let r={s:"x"};r.s+=true;`, `let a=["x"];a[0]*="!";`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
}

func TestCPPFrontendStringUpdatesTraps(t *testing.T) {
	for _, body := range []string{`let a=["x"];let i=1;a[i]+="!";`, `let r={rows:[{s:"x"}]};let i=-1;r.rows[i].s+="!";`} {
		checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`)
	}
}
