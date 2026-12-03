package cppfrontendtest

import "testing"

const classStaticSyntaxSource = `
class A {
 readonly value:uint8=1
 static Read(v:uint8=uint8(255)):uint8{return v+1}
 ReadInstance(v:int64=int64(A.Read())):int64{return int64(this.value)+v}
 static Chain(n:int64):B{return B.Build(n)}
 static Identity(v:uint8):uint8{return v}
}
class B {readonly n:int64;static Build(n:int64):B{return new B(n)}get total():int64{return this.n+2}}
class Names {static:int64;static Read(n:int64):int64{return n+4}}
type Alias=A
function Evaluate(x:int64):int64{
 let p=new Alias(uint8(x))
 const read:(v:uint8)=>uint8=Alias.Read
 const identity:(v:uint8)=>uint8=Alias["Identity"]
 const nested=():int64=>int64(A.Read())
 let names=new Names(1)
 names.static++
 Alias.Read?.(uint8(x))
 return p.ReadInstance()+int64(Alias.Read())+int64(read(uint8(x)))+int64(identity(uint8(x)))+Alias["Chain"](x%31).total+nested()+Names.Read(x%31)+names.static
}
function result():int64{return Evaluate(5)}`

func TestCPPFrontendClassStaticSyntax(t *testing.T) {
	checkScalarLoopDifferential(t, classStaticSyntaxSource, func(x int64) int64 { return 2*int64(uint8(x)) + int64(uint8(x)+1) + 2*(x%31) + 8 })
}
