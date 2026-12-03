package cppfrontendtest

import "testing"

const typeAliasesSource = `type Count=Later;type Flag=boolean;
const Adjust=(x:Count,y:Count=3):Count=>x+y;
function Evaluate(x:Count):Count{let value:Count=Adjust(x);const flag:Flag=x<0;return flag?Count(value*2):value;}
type Later=int64;
const result=():Count=>Evaluate(5);`

func TestCPPFrontendTypeAliasesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, typeAliasesSource, func(x int64) int64 {
		value := x + 3
		if x < 0 {
			return value * 2
		}
		return value
	})
}

func TestCPPFrontendTypeAliasesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`type A=A;`, `type A=B;type B=A;`, `type A=Missing;`,
		`type A=void;`, `type A=int64;type A=int64;`, `type int64=uint8;`,
		`type function=int64;`, `type 1=int64;`, `type A=int64`,
		`type A=int64|boolean;`, `type A={x:int64,x:boolean};`,
		`type A=int64;function A():int64{return 1;}`,
		`type A=uint8;function Bad():A{return 256;}`,
		`type A=boolean;function Bad():A{return A(1);}`,
		`function Bad():int64{type A=Missing;return 0;}`,
		`const Bad=():int64=>type A=int64;1;`,
	} {
		out, diagnostic, err := invoke(t, frontend, source+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid alias accepted: %s: %v", source, err)
		}
	}
}
