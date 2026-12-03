package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringSearchLastSource = `function Evaluate(x:int64):int64{
 const byte=stringFromBytes([uint8(x)]);const text=byte+"ababa\0\xff日本"+byte+"aba";
 const needles=["","aba","bab","ababa","\0\xff","日本",byte,"missing",text,text+"!"];
 let total=0;for(const [i,needle] of needles.entries()){total+=(i+1)*lastIndexOf(text,needle);}
 assert(lastIndexOf("aaaa","aa")==2);assert(lastIndexOf("","")==0);
 assert(lastIndexOf("","a")==-1);assert(lastIndexOf(text,"")==len(text));return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringSearchLastDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringSearchLastSource, func(x int64) int64 {
		b := string([]byte{byte(x)})
		text := b + "ababa\x00\xff日本" + b + "aba"
		var total int64
		for i, needle := range []string{"", "aba", "bab", "ababa", "\x00\xff", "日本", b, "missing", text, text + "!"} {
			total += int64(i+1) * int64(strings.LastIndex(text, needle))
		}
		return total
	})
}

func TestCPPFrontendStringSearchLastRejections(t *testing.T) {
	for _, call := range []string{`lastIndexOf()`, `lastIndexOf("a")`, `lastIndexOf("a",1)`, `lastIndexOf(true,"a")`, `lastIndexOf("a","b",0,0)`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{return `+call+`;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", call)
		}
	}
}

func TestCPPFrontendStringSearchLastSingleEvaluation(t *testing.T) {
	out, d, e := invoke(t, buildFrontend(t), `function Text():string{return "aaa";}function Needle():string{return "a";}function result():int64{return lastIndexOf(Text(),Needle());}`)
	if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
		t.Fatalf("operands: %v %s", e, d)
	}
}

func TestCPPFrontendStringSearchLastShadowing(t *testing.T) {
	checkScalarLoopDifferential(t, `function lastIndexOf(x:int64):int64{return x+1;}function Evaluate(x:int64):int64{return lastIndexOf(x);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x + 1 })
}
