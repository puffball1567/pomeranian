package cppfrontendtest

import (
	"strings"
	"testing"
)

const recordRestSource = `type Point={x:int64,y:int64,z:int64};
function Sum({x,...rest}:Point):int64{return x+rest.y+rest.z;}
function Evaluate(x:int64):int64{
 let source={x,y:x+1,z:x+2};let {x:head,...tail}=source;
 tail.y+=7;source.z+=9;
 ({x:head,...tail}={x:tail.z,y:head,z:tail.y});
 const {point:{x:a,...nested},...outer}={point:source,flag:true};
 let total=0;for(const [i,{x:first,...rest}] of [source,source].entries()){total+=i+first+rest.y+rest.z;}
 const {x:only,...empty}={x};const {...all}={};
 const {...values}={rows:[x,x+1],cb:(v:int64):int64=>v+3};
 const arrow=({x:first,...rest}:Point):int64=>first+rest.y;
 const [{...copy}]=[source];
 return head+tail.y+tail.z+a+nested.z+total+Sum(source)+(empty===all?1:0)+(outer.flag?1:0)+values.rows[1]+values.cb(x)+arrow(source)+copy.z+only;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendRecordRestDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, recordRestSource, func(x int64) int64 {
		type point struct{ x, y, z int64 }
		type remainder struct{ y, z int64 }
		source := point{x, x + 1, x + 2}
		head, tail := source.x, remainder{source.y, source.z}
		tail.y += 7
		source.z += 9
		head, tail = tail.z, remainder{head, tail.y}
		a, nested := source.x, remainder{source.y, source.z}
		var total int64
		for i, p := range [2]point{source, source} {
			total += int64(i) + p.x + p.y + p.z
		}
		sum := func(p point) int64 { return p.x + p.y + p.z }
		arrow := func(p point) int64 { return p.x + p.y }
		return head + tail.y + tail.z + a + nested.z + total + sum(source) + 1 + 1 + (x + 1) + (x + 3) + arrow(source) + source.z + x
	})
}

func TestCPPFrontendRecordRestRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let {...rest,}={x:1};`, `let {...rest,x}={x:1};`, `let {...a,...b}={x:1};`,
		`let {...{x}}={x:1};`, `let {...rest}=1;`, `let {missing,...rest}={x:1};`,
		`let {x,...x}={x:1};`, `const {...rest}={x:1};rest.x=2;`,
		`let rest={x:1};({...rest}={y:2});`, `let rest={x:true};({...rest}={x:1});`,
		`let {x,...rest}={x:1};let y=rest.x;`, `let {...rest}={x:1};let rest={x:2};`,
	} {
		out, d, e := invoke(t, frontend, `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid record rest: %s", body)
		}
	}
}

func TestCPPFrontendRecordRestSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Value():{x:int64,y:int64}{return {x:1,y:2};}function result():int64{const {x,...rest}=Value();return x+rest.y;}`)
	if e != nil {
		t.Fatalf("%v %s", e, d)
	}
	if strings.Count(string(out), `"op":"call"`) != 1 || strings.Contains(string(out), "record-rest") {
		t.Fatal("record rest did not use one snapshot")
	}
}

func TestCPPFrontendRecordRestTraps(t *testing.T) {
	for _, body := range []string{`const {x,...rest}={x:1/0,y:2};`, `const {...rest}={x:1/0};`, `const {x,...rest}={x:1,y:1/0};`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}
