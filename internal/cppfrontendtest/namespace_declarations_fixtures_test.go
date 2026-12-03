package cppfrontendtest

const namespaceDeclarationsSource = `
function Global(x:uint64):uint64{return x+uint64(31);}
function Step(x:uint64):uint64{return x+uint64(99);}
namespace Calc {
 function Step(x:uint64):uint64{return x*uint64(11400714819323198485)+uint64(7);}
 function Mix(x:uint64,y:uint64):uint64{return Step(x)^Alt.Step(y);}
 function Default(x:uint64,fn:(value:uint64)=>uint64=Step):uint64{return fn(x);}
 function Captured(x:uint64):uint64{const bias:uint64=11;const fn=(n:uint64):uint64=>Step(n)+bias;return fn(x);}
 function Shadow(x:uint64):uint64{const Step=(n:uint64):uint64=>n+uint64(13);const fn=(n:uint64):uint64=>Step(n);return fn(x);}
 function ParamShadow(x:uint64,Step:(value:uint64)=>uint64):uint64{return Step(x);}
 function Outer(x:uint64):uint64{return Global(x);}
}
namespace Alt {function Step(x:uint64):uint64{return x^uint64(1609587929392839161);}}
namespace Calc {
 function Identity<T>(value:T):T{return value;}
 function Sum(n:uint64):uint64{if(n==uint64(0)){return uint64(0);}return n+Sum(n-uint64(1));}
}
namespace Storage {
 function Make(x:uint64):Box<uint64>{return box(x);}
 function Read(value:Box<uint64>):uint64{return boxRead(value);}
 function Work(x:uint64):uint64{let value=Make(x);const first=Read(value);value=Make(x+uint64(3));return first+Read(value);}
}
function Evaluate(x:uint64,y:uint64):{values:[12]uint64,flags:[3]boolean}{
 return {values:[Calc.Step(x),Alt.Step(y),Calc.Mix(x,y),Calc.Default(x),Calc.Captured(x),Calc.Shadow(x),Calc.ParamShadow(x,Alt.Step),Calc.Identity<uint64>(y),Calc.Sum(x&uint64(15)),Storage.Work(x),Step(x),Calc.Outer(x)],flags:[Calc.Step(x)==Calc.Step(x),Calc.Step(x)==Alt.Step(x),Alt.Step(x)==Alt.Step(x)]};
}
function result():int64{return 42;}
`

func handwrittenNamespaceDeclarations(x, y uint64) []uint64 {
	step := func(n uint64) uint64 { return n*classOperatorMix + 7 }
	alt := func(n uint64) uint64 { return n ^ 1609587929392839161 }
	n := x & 15
	var total uint64
	for i := uint64(1); i <= n; i++ {
		total += i
	}
	equal := uint64(0)
	if step(x) == alt(x) {
		equal = 1
	}
	return []uint64{step(x), alt(y), step(x) ^ alt(y), step(x), step(x) + 11, x + 13, alt(x), y, total, x + x + 3, x + 99, x + 31, 1, equal, 1}
}
