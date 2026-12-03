package cppfrontendtest

import (
	"strings"
	"testing"
)

const arrayBuildSource = `function Window(a:[4]int64):[2]int64{return slice(a,1,3);}
function Evaluate(x:int64):int64{
 let source=[x,x+1,x+2,x+3];let middle=Window(source);middle[0]+=5;
 let rows=repeat([x,x+1],3);rows[0][0]+=7;
 const records=repeat({value:x,rows:[x+1]},2);
 const cb=(v:int64):int64=>v+2;const callbacks=slice(repeat(cb,3),1,3);
 const narrow:[2]uint8=repeat(7,2);const cut:[1]uint8=slice([1,2],1,2);
 const empty=repeat(x,0);const last=slice(source,4,4);const zero:[0]int64=slice([],0,0);
 const both=concat(slice(source,0,1),repeat(x+4,2));
 let total=0;for(const {value} of records){total+=value;}
 repeat(x,0);slice(source,1,1);
 return middle[0]+middle[1]+source[1]+rows[0][0]+rows[1][0]+records[1].rows[0]+callbacks[1](x)+int64(narrow[0])+int64(cut[0])+len(empty)+len(last)+len(zero)+both[2]+total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendArrayBuildDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayBuildSource, func(x int64) int64 {
		source := [4]int64{x, x + 1, x + 2, x + 3}
		middle := [2]int64{source[1], source[2]}
		middle[0] += 5
		value := [2]int64{x, x + 1}
		rows := [3][2]int64{value, value, value}
		rows[0][0] += 7
		type record struct {
			value int64
			rows  [1]int64
		}
		r := record{x, [1]int64{x + 1}}
		records := [2]record{r, r}
		cb := func(v int64) int64 { return v + 2 }
		callbacks := [2]func(int64) int64{cb, cb}
		both := [3]int64{source[0], x + 4, x + 4}
		var total int64
		for _, r := range records {
			total += r.value
		}
		return middle[0] + middle[1] + source[1] + rows[0][0] + rows[1][0] + records[1].rows[0] + callbacks[1](x) + 7 + 2 + both[2] + total
	})
}

func TestCPPFrontendArrayBuildRejections(t *testing.T) {
	for _, body := range []string{
		`const a=repeat(1);`, `const a=repeat(1,2,3);`, `const a=repeat(1,-1);`, `const a=repeat(1,4097);`,
		`let n=2;const a=repeat(1,n);`, `const a=repeat(1,4096+1);`, `const a=repeat([1,2],2049);`,
		`const a=slice([1,2],1);`, `const a=slice([1,2],0,3);`, `const a=slice([1,2],2,1);`,
		`const a=slice([1],-1,1);`, `const a=slice(1,0,0);`, `const a=repeat([],1);`,
		`const a:[1]uint8=repeat(256,1);`, `const a:[2]int64=repeat(1,3);`, `const a=repeat(1,true);`,
		`const a=repeat(1,2);a[0]=3;`, `let n=1;const a=slice([1],0,n);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid array builder: %s", body)
		}
	}
}

func TestCPPFrontendArrayBuildSingleEvaluation(t *testing.T) {
	for _, body := range []string{`const a=repeat(Value(),4);`, `const a=repeat(Value(),0);`, `const a=slice([Value()],0,0);`, `const a=slice([Value()],0,1);`} {
		out, d, e := invoke(t, buildFrontend(t), `function Value():int64{return 1;}function result():int64{`+body+`return 0;}`)
		if e != nil {
			t.Fatalf("%v %s", e, d)
		}
		if strings.Count(string(out), `"op":"call"`) != 1 {
			t.Fatal("array builder duplicated source")
		}
	}
}

func TestCPPFrontendArrayBuildTraps(t *testing.T) {
	for _, body := range []string{`repeat(1/0,0);`, `const a=slice([1/0],0,0);`, `const a=slice([1,1/0],0,1);`} {
		t.Run(body, func(t *testing.T) { checkCPPFrontendTrap(t, `function result():int64{`+body+`return 0;}`) })
	}
}

func TestCPPFrontendArrayBuildCapacity(t *testing.T) {
	checkScalarLoopDifferential(t, `function Evaluate(x:int64):int64{const all=repeat(x,4096);const cut=slice(all,4095,4096);return cut[0]+len(all);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 4096 })
}
