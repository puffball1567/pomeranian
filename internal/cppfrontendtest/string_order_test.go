package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringOrderSource = `function Compare(a:string,b:string):int64{
 let score=0;if(a<b){score+=1;}if(a<=b){score+=2;}if(a>b){score+=4;}if(a>=b){score+=8;}return score;
}
function Evaluate(x:int64):int64{
 const values=["","a","aa","ab","a\0","a\0b","\0","\x7f","\x80","\xff","日本語"];
 let total=0;
 for(const a of values){for(const b of values){total+=Compare(a,b);}}
 const byte=stringFromBytes([uint8(x)]);
 for(let i=0;i<256;i++){total+=Compare(byte,stringFromBytes([uint8(i)]));}
 if(x==0){
  for(let i=0;i<256;i++){for(let j=0;j<256;j++){
   const a=stringFromBytes([uint8(i)]);const b=stringFromBytes([uint8(j)]);
   assert((a<b)==(i<j));assert((a<=b)==(i<=j));assert((a>b)==(i>j));assert((a>=b)==(i>=j));
  }}
 }
 const picked=map(values,(s:string):boolean=>s<"b");
 for(const p of picked){if(p){total+=16;}}
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringOrderDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringOrderSource, func(x int64) int64 {
		compare := func(a, b string) int64 {
			var score int64
			if a < b {
				score += 1
			}
			if a <= b {
				score += 2
			}
			if a > b {
				score += 4
			}
			if a >= b {
				score += 8
			}
			return score
		}
		values := []string{"", "a", "aa", "ab", "a\x00", "a\x00b", "\x00", "\x7f", "\x80", "\xff", "日本語"}
		var total int64
		for _, a := range values {
			for _, b := range values {
				total += compare(a, b)
			}
		}
		value := string([]byte{byte(x)})
		for i := 0; i < 256; i++ {
			total += compare(value, string([]byte{byte(i)}))
		}
		for _, s := range values {
			if s < "b" {
				total += 16
			}
		}
		return total
	})
}

func TestCPPFrontendStringOrderRejections(t *testing.T) {
	for _, expression := range []string{`"a"<1`, `1<="a"`, `"a">true`, `false>="a"`, `["a"]<["b"]`, `"a"-"b"`} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{const invalid=`+expression+`;return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", expression)
		}
	}
}

func TestCPPFrontendStringOrderPrefixes(t *testing.T) {
	const source = `function Evaluate(x:int64):int64{
 const pairs=[{a:"a",b:"a\0"},{a:"a\0",b:"a\0b"},{a:"",b:"\0"},
 {a:"abc",b:"abd"},{a:"日本",b:"日本語"},{a:"\xff",b:"\xff\0"},
 {a:"\0b",b:"\0a"},{a:"same",b:"same"}];
 const p=pairs[uint64(x)%8];let score=0;
 if(p.a<p.b){score+=1;}if(p.a<=p.b){score+=2;}
 if(p.a>p.b){score+=4;}if(p.a>=p.b){score+=8;}return score;
 }function result():int64{return Evaluate(5);}`
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		pairs := [][2]string{{"a", "a\x00"}, {"a\x00", "a\x00b"}, {"", "\x00"},
			{"abc", "abd"}, {"日本", "日本語"}, {"\xff", "\xff\x00"}, {"\x00b", "\x00a"}, {"same", "same"}}
		p := pairs[uint64(x)%8]
		var score int64
		if p[0] < p[1] {
			score += 1
		}
		if p[0] <= p[1] {
			score += 2
		}
		if p[0] > p[1] {
			score += 4
		}
		if p[0] >= p[1] {
			score += 8
		}
		return score
	})
}

func TestCPPFrontendStringOrderSingleEvaluation(t *testing.T) {
	for _, op := range []string{"<", "<=", ">", ">="} {
		out, d, e := invoke(t, buildFrontend(t), `function Left():string{return "a";}function Right():string{return "b";}function result():int64{if(Left()`+op+`Right()){return 1;}return 0;}`)
		if e != nil || strings.Count(string(out), `"op":"call"`) != 2 {
			t.Fatalf("%s: %v %s", op, e, d)
		}
	}
}
