package cppfrontendtest

const nestedNamespacesSource = `
function Root(x:uint64):uint64{return x+uint64(1001);}
namespace Tree {
 function Step(x:uint64):uint64{return x*uint64(11400714819323198485)+uint64(7);}
 function Root(x:uint64):uint64{return x+uint64(31);}
 namespace Left {
  function Step(x:uint64):uint64{return x^uint64(1609587929392839161);}
  namespace Deep {
   function Mix(x:uint64,y:uint64):uint64{return Step(x)+Tree.Step(y)+Root(x);}
   function Default(x:uint64,fn:(value:uint64)=>uint64=Step):uint64{return fn(x);}
   function Capture(x:uint64):uint64{const bias:uint64=11;const fn=(n:uint64):uint64=>Step(n)+Root(n)+bias;return fn(x);}
   function Shadow(x:uint64):uint64{const Step=(n:uint64):uint64=>n+uint64(13);const fn=(n:uint64):uint64=>Step(n);return fn(x);}
   function Work(x:uint64,y:uint64):uint64{let value=box(x);const first=boxRead(value);value=box(y);return first+boxRead(value);}
   function Sum(n:uint64):uint64{if(n==uint64(0)){return uint64(0);}return n+Sum(n-uint64(1));}
  }
 }
 namespace Right {
  function Evaluate(x:uint64,y:uint64):uint64{return Left.Deep.Mix(x,y)^Step(y);}
 }
}
namespace Tree.Left.Deep {function Identity<T>(value:T):T{return value;}}
namespace Tree {namespace Left {function Evaluate(x:uint64,y:uint64):uint64{return Deep.Mix(x,y);}}}
function Evaluate(x:uint64,y:uint64):[11]uint64 {
 return [Tree.Step(x),Tree.Left.Step(x),Tree.Left.Deep.Mix(x,y),Tree.Right.Evaluate(x,y),Tree.Left.Evaluate(x,y),Tree.Left.Deep.Default(x),Tree.Left.Deep.Capture(x),Tree.Left.Deep.Shadow(x),Tree.Left.Deep.Identity<uint64>(y),Tree.Left.Deep.Work(x,y),Tree.Left.Deep.Sum(x&uint64(15))];
}
function result():int64{return 42;}
`

func handwrittenNestedNamespaces(x, y uint64) [11]uint64 {
	step := func(v uint64) uint64 { return v*11400714819323198485 + 7 }
	left := func(v uint64) uint64 { return v ^ 1609587929392839161 }
	mix := left(x) + step(y) + x + 31
	n := x & 15
	return [11]uint64{step(x), left(x), mix, mix ^ step(y), mix, left(x), left(x) + x + 31 + 11, x + 13, y, x + y, n * (n + 1) / 2}
}
