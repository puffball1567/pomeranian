package cppfrontendtest

import (
	"strconv"
	"testing"
)

const classPropertiesDeclarations = `
type Info={count:int64,text:string};type Fn=(n:int64)=>int64;
class Point{
 public constructor(readonly id:int64,public value:int64=id+1){id+=10;this.value+=2;}
 public get total():int64{return this.id+this.value;}
 public Shift(n:int64=this.id):Point{return new Point(this.id,this.value+n-2);}
 public static Make(n:int64):Point{return new Point(n);}
}
class Payload{
 public constructor(public text:string,readonly rows:[2]string,public info:Info,readonly point:Point,readonly call:Fn,offset:int64=3){
  text+="argument";rows[0]+="argument";info.count+=99;
  this.text+="body";this.rows[1]+="body";this.info.text+="body";this.info.count+=offset;
 }
 public Score():int64{return len(this.text)+len(this.rows[0])+len(this.rows[1])+len(this.info.text)+this.info.count+this.point.total+this.call(5);}
}
type Alias=Payload;
function Plus(n:int64):int64{return n+2;}
`

const classPropertiesSource = classPropertiesDeclarations + `
function Evaluate(x:int64):int64{
 const n=x%31;const text="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\0\xff"+formatInteger(x);
 const point=Point.Make(n);const bound=point.Shift;
 const input:[2]string=[text+"left",text+"right"];const info:Info={count:n,text:text+"meta"};
 let box=new Alias(text,input,info,point,Plus);const saved=box;
 box.text+="copy";box.info.count++;let detached=box.rows;detached[0]+="copy";
 assert(point.id==n);assert(point.value==n+3);assert(saved.rows[0]==input[0]);assert(info.count==n);
 assert(saved.text==text+"body");assert(box.rows[0]==input[0]);assert(bound().id==n);
 return box.Score()+saved.Score()+bound().total+len(detached[0])+len(info.text)+new Point(n,7).total;
}
function result():int64{return Evaluate(5);}`

type propertyPoint struct{ id, value int64 }

func makePropertyPoint(id, value int64) propertyPoint {
	p := propertyPoint{id, value}
	id += 10
	p.value += 2
	return p
}

type propertyPayload struct {
	text  string
	rows  [2]string
	count int64
	info  string
	point propertyPoint
	call  func(int64) int64
}

func makePropertyPayload(text string, rows [2]string, count int64, info string, point propertyPoint, call func(int64) int64, offset int64) propertyPayload {
	p := propertyPayload{text, rows, count, info, point, call}
	text += "argument"
	rows[0] += "argument"
	count += 99
	p.text += "body"
	p.rows[1] += "body"
	p.info += "body"
	p.count += offset
	return p
}

func (p propertyPayload) score() int64 {
	return int64(len(p.text)+len(p.rows[0])+len(p.rows[1])+len(p.info)) + p.count + p.point.id + p.point.value + p.call(5)
}

func classPropertiesOracle(x int64) int64 {
	n := x % 31
	text := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789\x00\xff" + strconv.FormatInt(x, 10)
	point := makePropertyPoint(n, n+1)
	shift := func() propertyPoint { return makePropertyPoint(point.id, point.value+point.id-2) }
	input := [2]string{text + "left", text + "right"}
	plus := func(v int64) int64 { return v + 2 }
	box := makePropertyPayload(text, input, n, text+"meta", point, plus, 3)
	saved := box
	box.text += "copy"
	box.count++
	detached := box.rows
	detached[0] += "copy"
	if point.id != n || point.value != n+3 || saved.rows[0] != input[0] || saved.text != text+"body" || box.rows[0] != input[0] || shift().id != n {
		panic("constructor property oracle copy mismatch")
	}
	moved := shift()
	explicit := makePropertyPoint(n, 7)
	return box.score() + saved.score() + moved.id + moved.value + int64(len(detached[0])+len(text+"meta")) + explicit.id + explicit.value
}

func TestCPPFrontendClassPropertiesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, classPropertiesSource, classPropertiesOracle)
}

func TestCPPFrontendClassPropertiesNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, classPropertiesSource, classPropertiesOracle)
}
