package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringsSource = `type Text=string;
function Decorate(value:Text,suffix:string="!"):string{return "["+value+"]"+suffix;}
function Evaluate(x:int64):int64{
 let value=x<0?"日本語":"hello";const original=value;
 value=Decorate(value);value+="\0\xff";
 const part=slice(value,1,len(value)-4);
 assert(part==original);assert(value!=original);
 assert(startsWith(value,"["));assert(endsWith(value,"\x00\xff"));
 assert(indexOf(value,original)==1);assert(indexOf(value,"missing")==-1);
 assert(len("")==0);assert(indexOf(value,"")==0);assert(startsWith(value,""));
 const escaped='a\n\r\t\\\"\'\0';assert(len(escaped)==8);
 let total=0;for(let i=0;i<len(value);i++){total+=int64(value[i]);}
 return total+len(part)+int64(value[uint64(x)%uint64(len(value))]);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringsSource, func(x int64) int64 {
		original := "hello"
		if x < 0 {
			original = "日本語"
		}
		value := "[" + original + "]!\x00\xff"
		total := int64(0)
		for i := range []byte(value) {
			total += int64(value[i])
		}
		return total + int64(len(original)) + int64(value[uint64(x)%uint64(len(value))])
	})
}

func TestCPPFrontendStringsRejections(t *testing.T) {
	for _, body := range []string{
		`const s="unterminated;return 0;`,
		`const s="\q";return 0;`, `const s="\xGG";return 0;`, `const s="\u0041";return 0;`,
		`const s="a"+1;return 0;`, `return int64("1");`, `return len(1);`,
		`return len(slice("a",true,1));`, `const a=["x",1];return 0;`, `const r:{text:int64}={text:"x"};return 0;`,
		`return indexOf("x",1);`, `const x="a"<1;return 0;`, `let s="abc";s[0]=uint8(0);return 0;`,
		`switch("a"){case 1:return 0;default:return 1;}`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
	for _, source := range []string{`function result():string{return "x";}`, `export c function Text(x:string):int64{return len(x);}`, `export c function Text():string{return "x";}`} {
		var out []byte
		var d string
		var e error
		if strings.HasPrefix(source, "export") {
			out, d, e = invokeLibrary(t, buildFrontend(t), source)
		} else {
			out, d, e = invoke(t, buildFrontend(t), source)
		}
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted ABI: %s", source)
		}
	}
}

func TestCPPFrontendStringsTraps(t *testing.T) {
	for _, body := range []string{`return int64("abc"[-1]);`, `return int64("abc"[3]);`, `return int64(""[0]);`, `return len(slice("abc",2,1));`, `return len(slice("abc",0,4));`, `return len(slice("abc",-1,1));`, `return int64("a"[uint64(18446744073709551615)]);`} {
		checkCPPFrontendTrap(t, `function result():int64{`+body+`}`)
	}
}

func TestCPPFrontendStringsSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Source():string{return "abc";}function First():int64{return 0;}function Last():int64{return 2;}function result():int64{return len(slice(Source(),First(),Last()));}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 3 {
		t.Fatalf("operand duplicated: %v %s", e, d)
	}
}
