package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringReplaceSource = `function Score(s:string):int64{
 let sum=len(s);for(let i=0;i<len(s);i++){sum+=int64(s[i])*(i+1);}return sum;
}
function Evaluate(x:int64):int64{
 const bytes:[3]uint8=[uint8(x),0,255];const text=stringFromBytes(bytes)+"aaaa";
 assert(includes(text,"\0\xff"));assert(includes(text,""));assert(!includes(text,"xyz"));
 assert(replaceAll("aaaaa","aa","b")=="bba");assert(replace("aaaa","aa","b")=="baa");
 assert(replaceAll("aa","a","aa")=="aaaa");assert(replaceAll("a","a","")=="");
 assert(replaceAll("","","x")=="x");assert(replaceAll("abc","z","!")=="abc");
 assert(replaceAll("日本語","",".")!=".日.本.語.");
 assert(len(replaceAll("日本語","","."))==19);
 return Score(replace(text,"aa","$&"))+Score(replaceAll(text,"aa","$&"))+
 Score(replaceAll(text,"\0\xff","!"))+Score(replaceAll(text,"","-"))+Score(replace(text,"","-"));
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringReplaceDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringReplaceSource, func(x int64) int64 {
		text := string([]byte{byte(x), 0, 255}) + "aaaa"
		// Empty search is defined at byte boundaries, not Go's UTF-8 rune boundaries.
		var inserted strings.Builder
		inserted.WriteByte('-')
		for i := 0; i < len(text); i++ {
			inserted.WriteByte(text[i])
			inserted.WriteByte('-')
		}
		var total int64
		for _, s := range []string{strings.Replace(text, "aa", "$&", 1), strings.ReplaceAll(text, "aa", "$&"), strings.ReplaceAll(text, "\x00\xff", "!"), inserted.String(), "-" + text} {
			total += int64(len(s))
			for i := 0; i < len(s); i++ {
				total += int64(s[i]) * int64(i+1)
			}
		}
		return total
	})
}

func TestCPPFrontendStringReplaceRejections(t *testing.T) {
	for _, call := range []string{`includes("a")`, `includes("a",1)`, `replace("a","a")`, `replace("a","a",1)`, `replaceAll("a",true,"b")`, `replaceAll(1,"a","b")`, `replaceAll("a","a","b","c")`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+call+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", call)
		}
	}
}

func TestCPPFrontendStringReplaceSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Text():string{return "aaa";}function Needle():string{return "a";}function Replacement():string{return "b";}function result():int64{return len(replaceAll(Text(),Needle(),Replacement()));}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 3 {
		t.Fatalf("duplicated operands: %v %s", e, d)
	}
}

func TestCPPFrontendStringReplaceShadowing(t *testing.T) {
	checkScalarLoopDifferential(t, `function includes(x:int64,y:int64):int64{return x+y;}function replace(x:int64):int64{return x+1;}function replaceAll(x:int64):int64{return x+2;}function Evaluate(x:int64):int64{return includes(replace(x),replaceAll(x));}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return (x + 1) + (x + 2) })
}
