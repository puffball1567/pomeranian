package cppfrontendtest

import (
	"fmt"
	"strconv"
	"testing"
)

const returnValueMoveSource = `type Row={text:string,words:[2]string};
function Build(s:string):Row{
 const text=s+"!";const words=[s,s+"?"];return {text:text,words:words};
}
function Duplicate(s:string):{a:string,b:string}{const text=s+"!";return {a:text,b:text};}
function Direct(s:string):{text:string}{return {text:s};}
function Nested(s:string):[2]Row{
 const first=Build(s);const second=Build(s+"!");return [first,second];
}
function WithCall(s:string):{text:string,size:int64}{const text=s+"!";return {text:text,size:len(Build(text).text)};}
function Arrow(s:string):Row{
 const build=(value:string):Row=>{const text=value+"!";return {text:text,words:[value,value]};};return build(s);
}
function Evaluate(x:int64):int64{
 const seed="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\0\xff"+formatInteger(x);
 const original=Build(seed);let changed=original;changed.text="changed";changed.words[0]="changed";
 let duplicate=Duplicate(seed);const savedDuplicate=duplicate;duplicate.a="updated";
 let nested=Nested(seed);const saved=nested;nested[0].text="changed";nested[1].words[0]="changed";
 const observed=WithCall(seed);const arrow=Arrow(seed);const direct=Direct(seed);
 assert(original.text==seed+"!");assert(original.words[0]==seed);assert(original.words[1]==seed+"?");
 assert(duplicate.b==seed+"!");assert(savedDuplicate.a==savedDuplicate.b);
 assert(saved[0].text==original.text);assert(saved[1].words[0]==seed+"!");
 assert(arrow.words[0]==seed);assert(arrow.words[1]==seed);assert(observed.text==seed+"!");assert(direct.text==seed);
 return len(original.text)+len(original.words[0])+len(original.words[1])+len(duplicate.b)+len(savedDuplicate.a)+len(saved[0].text)+len(saved[1].words[0])+observed.size+len(arrow.text)+len(arrow.words[0])+len(arrow.words[1])+len(direct.text)+int64(saved[0].text[len(seed)-1]);
}
function result():int64{let total=0;for(let i=0;i<512;i++){total+=Evaluate(i-256);}return total;}`

func returnValueMoveOracle(x int64) int64 {
	type row struct {
		text  string
		words [2]string
	}
	build := func(s string) row { return row{s + "!", [2]string{s, s + "?"}} }
	seed := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\x00\xff" + strconv.FormatInt(x, 10)
	original := build(seed)
	changed := original
	changed.text, changed.words[0] = "changed", "changed"
	duplicate := struct{ a, b string }{seed + "!", seed + "!"}
	savedDuplicate := duplicate
	duplicate.a = "updated"
	nested := [2]row{build(seed), build(seed + "!")}
	saved := nested
	nested[0].text, nested[1].words[0] = "changed", "changed"
	observed := struct {
		text string
		size int
	}{seed + "!", len(build(seed + "!").text)}
	arrow := row{seed + "!", [2]string{seed, seed}}
	direct := struct{ text string }{seed}
	return int64(len(original.text)+len(original.words[0])+len(original.words[1])+len(duplicate.b)+len(savedDuplicate.a)+len(saved[0].text)+len(saved[1].words[0])+observed.size+len(arrow.text)+len(arrow.words[0])+len(arrow.words[1])+len(direct.text)) + int64(saved[0].text[len(seed)-1])
}

func TestCPPFrontendReturnValueMoveDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, returnValueMoveSource, returnValueMoveOracle)
}

func TestCPPFrontendReturnValueMoveMemory(t *testing.T) {
	var want int64
	for i := int64(0); i < 512; i++ {
		want += returnValueMoveOracle(i - 256)
	}
	checkGeneratedStringsMemory(t, returnValueMoveSource, fmt.Sprintf("%d\n", want))
}
