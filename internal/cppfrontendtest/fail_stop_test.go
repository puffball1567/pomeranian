package cppfrontendtest

import (
	"strings"
	"testing"
)

const failStopSource = `function Route(x:int64):int64{
 switch(uint64(x)%uint64(3)){case uint64(0):return x;case uint64(1):return x;case uint64(2):return x;default:trap();}
}
function Never():[2]int64{trap();}
function Evaluate(x:int64):int64{
 assert(x==x);const ok=assert(true);
 for(let i=0;i<3;i++){if(i<0){trap();}assert(i<3);}
 if(ok){return Route(x)+1;}else{trap();}
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendFailStopDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, failStopSource, func(x int64) int64 { return x + 1 })
}

func TestCPPFrontendFailStopTraps(t *testing.T) {
	for _, source := range []string{
		`function result():int64{trap();}`,
		`function result():int64{assert(false);return 0;}`,
		`function result():int64{if(true){trap();}else{return 0;}}`,
		`function result():int64{switch(1){case 1:trap();default:return 0;}}`,
		`function result():int64{for(let i=0;i<1;i++){trap();}return 0;}`,
		`function result():int64{do{trap();}while(false);return 0;}`,
		`function Stop():int64{trap();}function result():int64{return Stop()+1;}`,
		`function result():int64{assert(1/0==0);return 0;}`,
	} {
		t.Run(source, func(t *testing.T) { checkCPPFrontendTrap(t, source) })
	}
}

func TestCPPFrontendFailStopRejections(t *testing.T) {
	for _, source := range []string{
		`function result():int64{trap(1);}`,
		`function result():int64{trap();return 0;}`,
		`function result():int64{const x=trap();return 0;}`,
		`function trap():void{}function result():int64{return 0;}`,
		`function result():int64{assert(1);return 0;}`,
		`function result():int64{assert();return 0;}`,
		`function result():int64{assert(true,false);return 0;}`,
	} {
		out, d, e := invoke(t, buildFrontend(t), source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("invalid failure control: %s", source)
		}
	}
}

func TestCPPFrontendFailStopSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Check():boolean{return true;}function result():int64{assert(Check());return 1;}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 1 {
		t.Fatalf("condition duplicated: %v %s", e, d)
	}
}
