package cppfrontendtest

import "testing"

const trailingCommasSource = `type Count=int64;
function Add(x:Count,y:Count=3,):Count{return x+y;}
const Twice=(x:Count,):Count=>x*2;
function Evaluate(x:int64,):int64{return Add(Twice(x,),)+Count(x,);}
const result=():int64=>Evaluate(5,);`

func TestCPPFrontendTrailingCommasDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, trailingCommasSource, func(x int64) int64 { return x*2 + 3 + x })
}

func TestCPPFrontendTrailingCommasRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function result(,):int64{return 0;}`,
		`function F(x:int64,,):int64{return x;}function result():int64{return F(1);}`,
		`function F(x:int64):int64{return x;}function result():int64{return F(,);}`,
		`function F(x:int64):int64{return x;}function result():int64{return F(1,,);}`,
		`function result():int64{return int64(,);}`,
		`function result():int64{return int64(1,2);}`,
		`function result():int64{let x=1,;return x;}`,
		`function result():int64{return (1,);}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid comma accepted: %s: %v", source, err)
		}
	}
}
