package cppfrontendtest

import (
	"strconv"
	"testing"
)

const classReadonlyDeclarations = `
function Plus(v:int64):int64{return v+3;}
function Minus(v:int64):int64{return v-2;}
type Info={count:int64,text:string};
type Fn=(v:int64)=>int64;
class Leaf{readonly id:int64;value:int64;}
class Bundle{
 readonly text:string;
 readonly rows:[2]string;
 readonly info:Info;
 readonly leaf:Leaf;
 readonly call:Fn;
 readonly offset:int64=7;
 value:int64=3;
 get total():int64{return len(this.text)+len(this.rows[0])+len(this.rows[1])+this.info.count+len(this.info.text)+this.leaf.id+this.leaf.value+this.call(1)+this.offset+this.value;}
 Read(v:int64=this.offset):int64{return this.total+v;}
}
type Alias=Bundle;
class Calculated{
 readonly text:string;
 readonly count:int64;
 readonly rows:[2]string;
 constructor(text:string,n:int64){
  this.text=text;this.count=n;
  if(n<0){this.count+=2;this.rows=[this.text+"neg",this.text];}
  else{this.count+=3;this.rows=[this.text+"pos",this.text+"!"];}
  this.text+="tail";
 }
 get total():int64{return len(this.text)+this.count+len(this.rows[0])+len(this.rows[1]);}
}
class Forward{items:[2]Leaf;}
class Names{readonly:int64;readonly get:int64;set:int64;}
`

const classReadonlySource = classReadonlyDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;const s="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff"+formatInteger(x);
 let box:Alias=new Alias(s,[s+"left",s+"right"],{count:3,text:s+"meta"},new Leaf(n,n+2),n<0?Minus:Plus);
 let text=box.text;let rows=box.rows;let info=box.info;let leaf=box.leaf;const call=box.call;
 text+="copy";rows[0]+="copy";info.text+="copy";info.count++;leaf.value+=4;
 const saved=box.total;box.value+=5;
 let holders:[2]Alias=[box,box];holders[0].value+=2;
 let outer=new Forward([new Leaf(n,3),new Leaf(n+1,4)]);outer.items[0].value+=2;
 let {text:detached,info:detachedInfo}=box;detached+="more";detachedInfo.count+=2;
 const {info:{count}}=box;
 const copied=new Calculated(s,n);
 const before=box.Read();box=new Bundle("new",["a","b"],{count:5,text:"m"},new Leaf(1,2),Plus,9,8);
 let names=new Names(1,2,3);names.readonly++;names.set++;
 return saved+before+box.Read(2)+holders[0].total+holders[1].total+copied.total+len(text)+len(rows[0])+info.count+len(info.text)+leaf.value+call(2)+len(detached)+detachedInfo.count+count+outer.items[0].id+outer.items[0].value+names.readonly+names.get+names.set;
}
function result():int64{return Evaluate(5);}`

type readonlyBox struct {
	text          string
	rows          [2]string
	count         int64
	info          string
	id, leaf      int64
	call          func(int64) int64
	offset, value int64
}

func (b readonlyBox) total() int64 {
	return int64(len(b.text)+len(b.rows[0])+len(b.rows[1])+len(b.info)) + b.count + b.id + b.leaf + b.call(1) + b.offset + b.value
}

func classReadonlyOracle(x int64) int64 {
	n := x % 31
	s := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff" + strconv.FormatInt(x, 10)
	call := func(v int64) int64 { return v + 3 }
	if n < 0 {
		call = func(v int64) int64 { return v - 2 }
	}
	b := readonlyBox{s, [2]string{s + "left", s + "right"}, 3, s + "meta", n, n + 2, call, 7, 3}
	text, rows, info, count, leaf := b.text, b.rows, b.info, b.count, b.leaf
	text += "copy"
	rows[0] += "copy"
	info += "copy"
	count++
	leaf += 4
	saved := b.total()
	b.value += 5
	holders := [2]readonlyBox{b, b}
	holders[0].value += 2
	detached, detachedCount := b.text+"more", b.count+2
	c := n + 3
	second := s + "!"
	if n < 0 {
		c = n + 2
		second = s
	}
	calculated := int64(len(s+"tail")+len(s+"pos")+len(second)) + c
	before := b.total() + b.offset
	b = readonlyBox{"new", [2]string{"a", "b"}, 5, "m", 1, 2, func(v int64) int64 { return v + 3 }, 9, 8}
	return saved + before + b.total() + 2 + holders[0].total() + holders[1].total() + calculated + int64(len(text)+len(rows[0])+len(info)) + count + leaf + call(2) + int64(len(detached)) + detachedCount + 3 + n + 5 + 2 + 2 + 4
}

func TestCPPFrontendClassReadonlyDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classReadonlySource, classReadonlyOracle)
}

func TestCPPFrontendClassReadonlyNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classReadonlySource, classReadonlyOracle)
}
