package cppfrontendtest

import (
	"strings"
	"testing"
)

const optionalTerminatorSource = `type N=int64
const WIDTH:N=2
 + 1
type Triple=[WIDTH]N
type Row={
 value:N
 flag:boolean
}
function Step(n:N):N{return n+1}
const callback=(n:N):N=>Step(n)
function Done():void{return /* restricted
 newline */ }
function Evaluate(x:int64):int64{
 const n=x%31
 const values:Triple=[n,2,3]
 let total=callback
 (n)
 + values[1]
 const row:Row={value:total,flag:n<0}
 let i=0
 outer:while(i<5){
  i++
  if(i==2){continue}
  if(i==4){break outer}
  total+=i
 }
 for(let j=0;j<3;j++){
  if(j==1){continue
  }
  total+=j
 }
 do{total+=1}while(false)
 switch(row.flag){
  case true:{total+=7}break
  default:{total-=7}break
 }
 for(const value of values){total+=value}
 Done()
 return total
 + row.value
}
function result():int64{return Evaluate(5)}`

func optionalTerminatorOracle(x int64) int64 {
	n := x % 31
	values := [3]int64{n, 2, 3}
	step := func(n int64) int64 { return n + 1 }
	total := step(n) + values[1]
	row := struct {
		value int64
		flag  bool
	}{total, n < 0}
	i := int64(0)
	for i < 5 {
		i++
		if i == 2 {
			continue
		}
		if i == 4 {
			break
		}
		total += i
	}
	for j := int64(0); j < 3; j++ {
		if j == 1 {
			continue
		}
		total += j
	}
	total++
	if row.flag {
		total += 7
	} else {
		total -= 7
	}
	for _, value := range values {
		total += value
	}
	return total + row.value
}

func TestCPPFrontendOptionalTerminatorsDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, optionalTerminatorSource, optionalTerminatorOracle)
}

func TestCPPFrontendOptionalTerminatorsNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, optionalTerminatorSource, optionalTerminatorOracle)
}

func TestCPPFrontendOptionalTerminatorsForms(t *testing.T) {
	frontend := buildFrontend(t)
	for name, pair := range map[string][2]string{
		"EOF alias":             {`function result():N{return 3} type N=int64`, `function result():N{return 3;} type N=int64;`},
		"EOF constant":          {`function result():int64{return N} const N:int64=3`, `function result():int64{return N;} const N:int64=3;`},
		"EOF expression arrow":  {`const result=():int64=>1`, `const result=():int64=>1;`},
		"EOF block arrow":       {`const result=():int64=>{return 1;}`, `const result=():int64=>{return 1;};`},
		"record members":        {"type R={x:int64\ny:int64}\nfunction result():int64{let r:R={x:1,y:2}\nreturn r.x+r.y}", `type R={x:int64;y:int64};function result():int64{let r:R={x:1,y:2};return r.x+r.y;}`},
		"inline record":         {"function result():int64{let r:{x:int64\ny:int64}={x:1,y:2}\nreturn r.x+r.y}", `function result():int64{let r:{x:int64;y:int64}={x:1,y:2};return r.x+r.y;}`},
		"block comment":         {"function result():int64{let x=1/* gap\n*/let y=2\nreturn x+y}", `function result():int64{let x=1;let y=2;return x+y;}`},
		"CRLF":                  {"function result():int64{\r\nlet x=1\r\nx++\r\nreturn x\r\n}", `function result():int64{let x=1;x++;return x;}`},
		"CR":                    {"function result():int64{let x=1\rx++\rreturn x}", `function result():int64{let x=1;x++;return x;}`},
		"return boundary":       {"function V():void{return\n}\nfunction result():int64{V()\nreturn 4}", `function V():void{return;}function result():int64{V();return 4;}`},
		"continued return":      {"function F(x:int64):int64{return x}\nfunction result():int64{return F\n(1)\n+2}", `function F(x:int64):int64{return x;}function result():int64{return F(1)+2;}`},
		"conditional separator": {"function result():int64{if(let x=2;x>0){return x}else{return 0}}", `function result():int64{if(let x=2;x>0){return x;}else{return 0;}}`},
		"scope arrow":           {"function result():int64{const f=(x:int64):int64=>{return x+1}\nreturn f(2)}", `function result():int64{const f=(x:int64):int64=>{return x+1;};return f(2);}`},
	} {
		t.Run(name, func(t *testing.T) {
			got, diagnostic, err := invoke(t, frontend, pair[0])
			if err != nil {
				t.Fatalf("optional: %v %s", err, diagnostic)
			}
			want, diagnostic, err := invoke(t, frontend, pair[1])
			if err != nil || string(got) != string(want) {
				t.Fatalf("terminator changed KIR: %v %s\ngot %s\nwant %s", err, diagnostic, got, want)
			}
		})
	}
}

func TestCPPFrontendOptionalTerminatorsLibrary(t *testing.T) {
	frontend := buildFrontend(t)
	source := "type N=int64\nexport function add(x:N):N{return x+1}\nexport c function sub(x:N):N{return x-1}"
	got, diagnostic, err := invoke(t, frontend, source, "--library")
	if err != nil {
		t.Fatalf("optional library: %v %s", err, diagnostic)
	}
	want, diagnostic, err := invoke(t, frontend, `type N=int64;export function add(x:N):N{return x+1;}export c function sub(x:N):N{return x-1;}`, "--library")
	if err != nil || string(got) != string(want) {
		t.Fatalf("library terminators changed KIR: %v %s", err, diagnostic)
	}
}

func TestCPPFrontendOptionalTerminatorsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for name, source := range map[string]string{
		"same line bindings":        `function result():int64{let x=1 let y=2;return x+y;}`,
		"same line calls":           `function V():void{}function result():int64{V() V();return 0;}`,
		"same line alias":           `type N=int64 function result():N{return 0;}`,
		"same line constant":        `const N:int64=1 function result():int64{return N;}`,
		"same line arrows":          `const A=():int64=>1 const result=():int64=>A();`,
		"single line comment":       `function result():int64{let x=1/* no break */let y=2;return x+y;}`,
		"escaped newline string":    `function result():int64{let s="a\nb" let x=2;return x;}`,
		"for initializer":           "function result():int64{for(let i=0\ni<3;i++){}return 0}",
		"for condition":             "function result():int64{for(let i=0;i<3\ni++){}return 0}",
		"conditional initializer":   "function result():int64{if(let x=1\nx>0){return x}return 0}",
		"incomplete initializer":    "function result():int64{let x=\nlet y=2\nreturn y}",
		"incomplete call":           "function result():int64{return min(1\n}",
		"return restricted newline": "function result():int64{return\n3}",
		"break label newline":       "function result():int64{outer:while(true){break\nouter}\nreturn 0}",
		"record same line":          "type R={x:int64 y:int64}\nfunction result():int64{return 0}",
		"template text newline":     templateSource("function result():int64{let s=§a\nb§ let x=2;return x;}"),
	} {
		t.Run(name, func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, source)
			if err == nil || len(out) != 0 || strings.TrimSpace(diagnostic) == "" {
				t.Fatalf("invalid separator accepted: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendOptionalTerminatorsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{source: optionalTerminatorSource},
		{source: templateSource(optionalTerminatorBytesSource)},
		{source: "function result():int64{let x=1\nlet y=\nreturn x}", reject: true},
		{source: "type R={x:int64\ny:int64}\nconst N:int64=1\nfunction result():int64{return N}\ntype Bad=", reject: true},
	})
}
