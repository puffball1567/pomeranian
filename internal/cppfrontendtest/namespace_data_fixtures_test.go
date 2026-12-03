package cppfrontendtest

const namespaceDataTypeShadowSource = `namespace Word{function value():int64{return 1;}}namespace N{type Word=int64;const Value:Word=Word(42);function run():Word{return Value;}}function result():int64{return N.run();}`

const namespaceDataSource = `
type Word=int32;
const Width:int64=99;
const Bias:uint64=1001;
namespace Alias=Config;
namespace Config {
 type Pair=[Width]Word;
 const Data:Pair=[20,22];
 const Default:Point={Word:Word(20),Width:Word(22)};
 type Point={Word:Word;Width:Word};
 const Bias:Word=Word(31);
 const Width:int64=2;
 type Word=uint64;
 type Owned={value:Box<Word>;code:Word};
 function Make(x:Word):Owned{return {value:box(x),code:x+Bias};}
 function Read(value:Owned):Word{return boxRead(value.value)+value.code;}
 function OwnerWork(x:Word,y:Word):Word{let value=Make(x);const before=Read(value);value=Make(y);return before+Read(value);}
 function Sum(x:Word,y:Word=Bias):Word{const copy:Pair=Data;return x+y+Bias+copy[0]+copy[1];}
 function Shadow(x:Word):Word{const Bias=x+Word(11);const fn=(n:Word):Word=>n+Bias;return fn(x);}
 function Local(x:Word):Word{type Small=int16;const value:Small=Small(x);return Word(value);}
 namespace Inner {
  const Bias:Word=Word(7);
  type Word=uint32;
  function Calculate(x:uint64):uint64{const narrowed:Word=Word(x);return uint64(narrowed)+uint64(Bias);}
 }
}
type Outside=[Alias.Width]Alias.Word;
const OutsideData:Outside=Alias.Data;
function Evaluate(x:uint64,y:uint64):[13]uint64 {
 const point:Alias.Point=Alias.Default;
 const copy:Config.Pair=OutsideData;
 return [Alias.Sum(x,y),Config.OwnerWork(x,y),Alias.Shadow(x),Config.Inner.Calculate(x),Alias.Data[0],Alias.Data[1],point.Word,point.Width,uint64(Alias.Width),Alias.Bias,Config.Local(x),copy[0]+copy[1],Alias.Sum(x)];
}
function result():int64{return 42;}
`

func handwrittenNamespaceData(x, y uint64) [13]uint64 {
	return [13]uint64{x + y + 73, 2*x + 2*y + 62, 2*x + 11, uint64(uint32(x)) + 7, 20, 22, 20, 22, 2, 31, uint64(int16(x)), 42, x + 104}
}
