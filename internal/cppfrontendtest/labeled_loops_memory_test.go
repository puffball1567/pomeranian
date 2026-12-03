package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const labeledNativeSource = `import cpp {Reset,Calls,Add,AppendText} from "demo";
function Evaluate(x:int64):string{
 Reset();let trace="";const mode=int64(uint64(x)%uint64(4));
 outer:for(let i=0;Add(uint64(i),0)<uint64(4);i++,Add(1,1)){
  const payload=AppendText("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",formatInteger(x));
  trace+=payload;
  inner:for(let j=0;j<3;j++){
   let k=0;
   while(k<3){k++;
    const owned={text:payload,rows:[payload,payload+"!"]};
    trace+=formatInteger(i)+","+formatInteger(j)+","+formatInteger(k)+";";
    if(k==1 && j==mode){continue inner;}
    if(k==2 && i==mode){continue outer;}
    if(k==3 && i==3){break outer;}
    assert(owned.rows[0]==payload);
   }
  }
 }
 let n=0;
 tail:do{n++;
  for(let j=0;j<3;j++){
   let text=AppendText("abcdefghijklmnopqrstuvwxyz0123456789",formatInteger(n));
   if(n==1){continue tail;}
   if(n==2 && mode==0){break tail;}
   trace+=text;
  }
 }while(Add(uint64(n),0)<uint64(3));
 // String snapshot iteration and a jump through two nested switches.
 bytes:for(const [index,byte] of "a\0\xff".entries()){
  switch(index){case 0:switch(byte){default:continue bytes;}default:break bytes;}
 }
 return trace+"|"+formatInteger(Calls())+"|"+formatInteger(n);
}function result():int64{return len(Evaluate(5));}`

func labeledNativeOracle(x int64) string {
	var calls uint64
	add := func(a, b uint64) uint64 { calls++; return a + b }
	appendText := func(a, b string) string { calls++; return a + b }
	mode := int64(uint64(x) % 4)
	var trace strings.Builder
outer:
	for i := int64(0); add(uint64(i), 0) < 4; func() { i++; add(1, 1) }() {
		payload := appendText("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", fmt.Sprint(x))
		trace.WriteString(payload)
	inner:
		for j := int64(0); j < 3; j++ {
			k := int64(0)
			for k < 3 {
				k++
				fmt.Fprintf(&trace, "%d,%d,%d;", i, j, k)
				if k == 1 && j == mode {
					continue inner
				}
				if k == 2 && i == mode {
					continue outer
				}
				if k == 3 && i == 3 {
					break outer
				}
			}
		}
	}
	n := int64(0)
tail:
	for first := true; first || add(uint64(n), 0) < 3; first = false {
		n++
		for j := 0; j < 3; j++ {
			text := appendText("abcdefghijklmnopqrstuvwxyz0123456789", fmt.Sprint(n))
			if n == 1 {
				continue tail
			}
			if n == 2 && mode == 0 {
				break tail
			}
			trace.WriteString(text)
		}
	}
	fmt.Fprintf(&trace, "|%d|%d", calls, n)
	return trace.String()
}

func TestCPPFrontendLabeledLoopsEvaluationAndMemory(t *testing.T) {
	checkTemplateOutput(t, labeledNativeSource, labeledNativeOracle, true)
}

func TestCPPFrontendLabeledLoopsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{labeledForSource, false},
		{labeledWhileDoSource, false},
		{labeledRangeSource, false},
		{`function result():int64{outer:while(true){while(true){break outer;}}return 0;}`, false},
		{`function result():int64{outer:while(true){outer:while(true){break outer;}}return 0;}`, true},
		{`function result():int64{while(true){continue absent;}return 0;}`, true},
	})
}
