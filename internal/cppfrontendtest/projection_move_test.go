package cppfrontendtest

import (
	"fmt"
	"strconv"
	"testing"
)

const projectionMoveSource = `type Row={text:string,words:[2]string,child:{text:string},size:int64};
function Build(s:string):Row{return {text:s+"!",words:[s,s+"?"],child:{text:s+"#"},size:len(s)};}
function Unique(s:string):int64{
 const row=Build(s);let text=row.text;let words=row.words;let child=row.child;const size=row.size;
 const savedWords=words;const savedChild=child;words[0]="changed";child.text="changed";text+="!";
 assert(savedWords[0]==s);assert(savedWords[1]==s+"?");assert(savedChild.text==s+"#");
 return len(text)+len(savedWords[0])+len(savedWords[1])+len(savedChild.text)+size;
}
function Repeated(s:string):int64{
 const row=Build(s);let first=row.text;const second=row.text;const words=row.words;
 first="changed";assert(second==s+"!");return len(second)+len(words[0])+len(words[1]);
}
function Later(s:string,x:int64):int64{
 let row=Build(s);let text=row.text;const words=row.words;const child=row.child;
 text="changed";assert(row.text==s+"!");
 const snapshot=row;const captured=():string=>snapshot.text;
 if(x<0){assert(row.words[0]==s);}else{assert(row.child.text==s+"#");}
 let count=0;while(count<2){assert(row.text==s+"!");count++;}
 row.words[0]="updated";assert(words[0]==s);
 return len(captured())+len(words[0])+len(words[1])+len(child.text);
}
function Captured(s:string):int64{
 const row=Build(s);const text=row.text;const words=row.words;const child=row.child;
 const read=():string=>row.text;assert(read()==s+"!");
 return len(read())+len(text)+len(words[0])+len(words[1])+len(child.text);
}
function Interrupted(s:string):int64{
 const row=Build(s);const text=row.text;assert(len(s)>0);const words=row.words;
 assert(text==s+"!");assert(words[0]==s);return len(text)+len(words[0])+len(words[1]);
}
function Copied(s:string):int64{
 const original=Build(s);const row=original;let text=row.text;let words=row.words;const child=row.child;
 text="changed";words[0]="changed";assert(original.text==s+"!");assert(original.words[0]==s);
 return len(original.text)+len(original.words[0])+len(child.text);
}
function Evaluate(x:int64):int64{
 const seed="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\0\xff"+formatInteger(x);
 let total=Unique(seed)+Repeated(seed)+Later(seed,x)+Captured(seed)+Interrupted(seed)+Copied(seed);
 for(let i=0;i<3;i++){
  const row=Build(seed);const text=row.text;const words=row.words;const child=row.child;
  total+=len(text)+len(words[0])+len(words[1])+len(child.text);
 }
 return total+int64(seed[len(seed)-1]);
}
function result():int64{let total=0;for(let i=0;i<512;i++){total+=Evaluate(i-256);}return total;}`

func projectionMoveOracle(x int64) int64 {
	type row struct {
		text  string
		words [2]string
		child struct{ text string }
		size  int
	}
	build := func(s string) row { return row{s + "!", [2]string{s, s + "?"}, struct{ text string }{s + "#"}, len(s)} }
	seed := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\x00\xff" + strconv.FormatInt(x, 10)
	unique := func(s string) int {
		r := build(s)
		text, words, child, size := r.text, r.words, r.child, r.size
		savedWords, savedChild := words, child
		words[0], child.text = "changed", "changed"
		text += "!"
		return len(text) + len(savedWords[0]) + len(savedWords[1]) + len(savedChild.text) + size
	}
	repeated := func(s string) int {
		r := build(s)
		first, second, words := r.text, r.text, r.words
		first = "changed"
		_ = first
		return len(second) + len(words[0]) + len(words[1])
	}
	later := func(s string) int {
		r := build(s)
		text, words, child := r.text, r.words, r.child
		text = "changed"
		_ = text
		snapshot := r
		captured := func() string { return snapshot.text }
		r.words[0] = "updated"
		return len(captured()) + len(words[0]) + len(words[1]) + len(child.text)
	}
	captured := func(s string) int {
		r := build(s)
		text, words, child := r.text, r.words, r.child
		read := func() string { return r.text }
		return len(read()) + len(text) + len(words[0]) + len(words[1]) + len(child.text)
	}
	interrupted := func(s string) int {
		r := build(s)
		text, words := r.text, r.words
		return len(text) + len(words[0]) + len(words[1])
	}
	copied := func(s string) int {
		original := build(s)
		r := original
		text, words, child := r.text, r.words, r.child
		text, words[0] = "changed", "changed"
		_ = text
		return len(original.text) + len(original.words[0]) + len(child.text)
	}
	total := unique(seed) + repeated(seed) + later(seed) + captured(seed) + interrupted(seed) + copied(seed)
	for i := 0; i < 3; i++ {
		r := build(seed)
		text, words, child := r.text, r.words, r.child
		total += len(text) + len(words[0]) + len(words[1]) + len(child.text)
	}
	return int64(total) + int64(seed[len(seed)-1])
}

func TestCPPFrontendProjectionMoveDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, projectionMoveSource, projectionMoveOracle)
}

func TestCPPFrontendProjectionMoveMemory(t *testing.T) {
	var want int64
	for i := int64(0); i < 512; i++ {
		want += projectionMoveOracle(i - 256)
	}
	checkGeneratedStringsMemory(t, projectionMoveSource, fmt.Sprintf("%d\n", want))
}
