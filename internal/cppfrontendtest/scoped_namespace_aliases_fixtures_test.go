package cppfrontendtest

const scopedNamespaceAliasSource = `
namespace Public=App;
namespace Root=Public.Local;
namespace Library {
 namespace Numbers {
  type Word=uint64;
  const Width:int64=2;
  const Bias:Word=31;
  type Pair=[Width]Word;
  const Data:Pair=[20,22];
  type Owned={value:Box<Word>;code:Word};
  function make(x:Word):Owned{return {value:box(x),code:x+Bias};}
  function read(value:Owned):Word{return boxRead(value.value)+value.code;}
  function work(x:Word,y:Word):Word{let value=make(x);const before=read(value);value=make(y);return before+read(value);}
  function sum(x:Word,y:Word=Bias):Word{return x+y;}
  function identity<T>(x:T):T{return x;}
 }
 namespace Narrow {
  type Word=uint32;
  function value(x:uint64):uint64{return uint64(Word(x))+7;}
 }
}
namespace App {
 namespace N=Local;
 namespace Local=Library.Numbers;
 type Row=[N.Width]N.Word;
 const Copy:Row=N.Data;
 function run(x:N.Word,y:N.Word=N.Bias):N.Word{return N.sum(x,y);}
 function owner(x:N.Word,y:N.Word):N.Word{return Local.work(x,y);}
 function callback(x:N.Word):N.Word{const fn:(value:N.Word)=>N.Word=N.identity<N.Word>;return fn(x);}
 namespace Inner {
  namespace N=Library.Narrow;
  function value(x:uint64):uint64{return N.value(x);}
 }
}
function Evaluate(x:uint64,y:uint64):[10]uint64 {
 return [Public.run(x,y),Public.owner(x,y),Public.Inner.value(x),Public.Copy[0],Public.Copy[1],uint64(Public.N.Width),Root.sum(x),App.callback(y),Root.identity<Root.Word>(x),App.run(y)];
}
function result():int64{return 42;}
`

func handwrittenScopedNamespaceAliases(x, y uint64) [10]uint64 {
	return [10]uint64{x + y, 2*x + 2*y + 62, uint64(uint32(x)) + 7, 20, 22, 2, x + 31, y, x, y + 31}
}
