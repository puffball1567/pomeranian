package cppfrontendtest

import "testing"

var classConstantSyntaxCases = []struct {
	name, source string
	oracle       func(int64) int64
}{
	{"optional terminators and contextual fields", `type Alias=A
class A {
 public static readonly readonly:int64=7
 static readonly width:int64=2
 static readonly rows:[Alias.width]int64=[3,4]
 static Read(n:int64=Alias.readonly):int64{return n+Alias.rows[0]}
}
class B{static:int64;readonly:int64}
function Evaluate(x:int64):int64{return Alias.Read()+A["readonly"]+new B(x%31,2).static}
function result():int64{return Evaluate(5)}`, func(x int64) int64 { return 17 + x%31 }},
	{"dependent widths and alias chains", `type Final=First;type First=A;
class A{static readonly count:Size=B.width;static readonly rows:[Final.count]int64=[7,8,9];values:[A.count]int64;}
type Size=uint16;class B{static readonly width:Size=3;}
const LENGTH:int64=len(First.rows);type Row=[LENGTH]int64;
function Evaluate(x:int64):int64{let row:Row=A.rows;row[1]+=x%31;const p=new Final(row);return p.values[1]+len(p.values)+A.rows[1];}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return 19 + x%31 }},
	{"nested owning constants and intrinsic folding", `type Item={text:string,v:[2]int64};
class A{static readonly item:Item={text:"\0\xff",v:toSorted([4,-3])};static readonly table:[2]Item=repeat(A.item,2);static readonly bytes:[2]uint8=toBytesLE(uint16(258));static readonly empty:[0]int64=[];}
const P:{text:string,v:[2]int64}={...A.item,text:A.table[1].text+"!"};
function Evaluate(x:int64):int64{let t=A.table;t[0].v[0]+=x%31;t[1].text+="tail";return t[0].v[0]+A.item.v[0]+t[0].v[1]+len(t[1].text)+len(P.text)+int64(A.bytes[0])+int64(A.bytes[1])+len(A.empty);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x%31 + 10 }},
	{"narrow constants and constructor defaults", `class A{static readonly n:int8=-128;static readonly byte:uint8=uint8(258);static readonly flag:boolean=true;constructor(public value:int64=int64(A.n),readonly text:string="tail"){}get total():int64{return this.value+len(this.text);}}
function Evaluate(x:int64):int64{const p=new A(x%31);return p.total+new A().total+int64(A.byte)+(A.flag?7:0);}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return x%31 - 111 }},
}

func TestCPPFrontendClassConstantsSyntax(t *testing.T) {
	for _, test := range classConstantSyntaxCases {
		t.Run(test.name, func(t *testing.T) {
			checkScalarLoopDifferential(t, test.source, test.oracle)
		})
	}
}
