package cppfrontendtest

import (
	"os/exec"
	"strings"
	"testing"
)

func mapRejections() []string {
	var sources []string
	for _, body := range []string{
		`let m=new Map<float64,int64>();return 0;`, `let m=new Map<void,int64>();return 0;`,
		`let m=new Map<int64,void>();return 0;`, `let m=new Map<[2]int64,int64>();return 0;`,
		`let m=new Map<int64,{v:Box<int64>}>();return 0;`, `let m=new Map<int64,(v:Channel<int64>)=>int64>();return 0;`,
		`let m=new Map<int64,int64>(1);return 0;`, `let m:Map<int64,int64> = {};return 0;`,
		`let m:Map<int64,int64> = [];return 0;`, `let m:Map<int64,int64>;return len(m);`,
		`let m=new Map<int64,int64>();mapSet(m,true,1);return 0;`,
		`let m=new Map<int8,int8>();mapSet(m,128,1);return 0;`,
		`let m=new Map<uint8,uint8>();mapSet(m,1,-1);return 0;`,
		`let m=new Map<int64,int64>();mapSet(m,1,true);return 0;`,
		`let m=new Map<int64,int64>();mapSet(m,1);return 0;`,
		`let m=new Map<int64,int64>();mapSet(m,1,2,3);return 0;`,
		`let m=new Map<int64,int64>();mapGet(m);return 0;`,
		`let m=new Map<int64,int64>();mapGet(m,1,2);return 0;`,
		`let m=new Map<int64,int64>();mapHas(m,true);return 0;`,
		`let m=new Map<int64,int64>();mapDelete(m,1.0);return 0;`,
		`mapGet([1],0);return 0;`, `mapSet(1,2,3);return 0;`,
		`let m=new Map<int64,int64>();return m[0];`, `let m=new Map<int64,int64>();m[0]=1;return 0;`,
		`let m=new Map<int64,int64>();const same=m==m;return 0;`,
		`let m=new Map<int64,int64>();const r={m:m};const same=r==r;return 0;`,
		`const m=new Map<int64,int64>();m=mapSet(m,1,2);return 0;`,
		`let m=new Map<int64,int64>();append(m,1);return 0;`,
		`let m=new Map<int64,int64>();let [v]=m;return v;`,
		`let m=new Map<int64,float32>();mapSet(m,1,float64(1));return 0;`,
		`return sizeOf<Map<int64,int64>>();`,
	} {
		sources = append(sources, `function result():int64{`+body+`}`)
	}
	return append(sources,
		`const M:Map<int64,int64> = new Map<int64,int64>();function result():int64{return len(M);}`,
		`function result():Map<int64,int64>{return new Map<int64,int64>();}`,
		`type Bad=Map<int64,Map<int64,Box<int64>> >;function result():int64{return 0;}`,
		`type Bad=Map<`+strings.Repeat("[1]", 40)+`int64,int64>;function result():int64{return 0;}`)
}
func TestCPPFrontendMapsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range mapRejections() {
		out, diag, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
}
func TestCPPFrontendMapsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{mapSource, false}, {`function unused(m:[0]Map<string,string>):void{}function result():int64{return 0;}`, false}}
	for _, source := range mapRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d valid/rejected sources x three compiler memory modes = %d checks; no generated runtime crash controls", len(cases), len(cases)*3)
}
