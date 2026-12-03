package cppfrontendtest

import "testing"

const classGettersSyntaxSource = `function total(x:int64):int64{return x+1}
class A {
 n:int64=7
 get total():int64 {return this.n+2}
 get get():boolean {return this.n>0}
 get byte():uint8 {return 255}
 get small():[2]uint8 {return [1,255]}
 get text():string {return "abc"}
 get narrowRecord():{byte:uint8;value:int64} {return {byte:255,value:this.total}}
 Read(v:int64=this.total):int64 {const total=99;return this.total+v+total}
}
type Alias=A
function Evaluate(x:int64):int64{
 let a=new Alias(x%31)
 const total=2
 const first=a.total
 const bytes=a.small
 const record=a.narrowRecord
 const text=a.text
 a.n+=3
 return first+a.total+a.Read()+total+int64(a.byte)+int64(bytes[0])+int64(bytes[1])+int64(record.byte)+record.value+len(text)+(a.get?7:2)
}
function result():int64{return Evaluate(5)}`

func TestCPPFrontendClassGettersSyntax(t *testing.T) {
	checkScalarLoopDifferential(t, classGettersSyntaxSource, func(x int64) int64 {
		n := x % 31
		first := n + 2
		n += 3
		flag := int64(2)
		if n > 0 {
			flag = 7
		}
		return first + (n + 2) + 2*(n+2) + 99 + 2 + 255 + 1 + 255 + 255 + first + 3 + flag
	})
}
