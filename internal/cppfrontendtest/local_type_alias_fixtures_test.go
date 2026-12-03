package cppfrontendtest

import (
	"fmt"
	"strings"
)

const localAliasResult = `{rows:[4]Array<T>,tables:[3]Map<string,T>,flags:[4]boolean,value:T}`
const localAliasCore = `
function First<T extends comparable>(a:T,b:T):T{return a;}
function Last<T extends comparable>(a:T,b:T):T{return b;}
export function Observe<T extends comparable>(a:T,b:T,flag:boolean):` + localAliasResult + `{
  type LocalElement=T;
  type LocalPair=[2]LocalElement;
  type LocalHandler=(a:LocalElement,b:LocalElement)=>LocalElement;
  type LocalTable=Map<string,LocalElement>;
  type LocalPacket={items:Array<LocalElement>,pair:LocalPair,table:LocalTable,fn:LocalHandler};
  const original:LocalPacket={items:[a,b],pair:[a,b],table:mapSet(new Map<string,LocalElement>(),"leaf",a),fn:flag?First<T>:Last<T>};
  const capture=():LocalPacket=>original;
  let changed:LocalPacket=capture();
  changed.items=arrayWrite(changed.items,0,b).value;
  changed.table=mapSet(changed.table,"leaf",b);
  let inner:LocalPair=[b,a];
  {
    type LocalTable=LocalPair;
    const pair:LocalTable=[a,b];inner=pair;
  }
  const restored:LocalTable=original.table;
  type LocalChecked={ok:boolean,value:LocalTable};
  const missing:LocalChecked=mapGet(new Map<string,LocalTable>(),"absent");
  const mapped=map(original.items,(v:LocalElement):LocalElement=>v);
  const selected:LocalHandler=original.fn;
  return {rows:[original.items,changed.items,mapped,[inner[0],inner[1]]],tables:[restored,changed.table,missing.value],flags:[missing.ok,selected==null,mapHas(restored,"leaf"),mapHas(missing.value,"leaf")],value:selected(a,b)};
}
`

func localAliasFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&main, `function Run%s(x:uint64,y:uint64,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.Observe(a,b,flag);}`, f.name, strings.ReplaceAll(localAliasResult, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	main.WriteString(`function result():int64{return Runint64(20,22,true).value;}`)
	return map[string]string{"core.kirsrc": localAliasCore, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": main.String()}
}

const localAliasNumeric = `
function Evaluate(seed:int64):int64{
  type Small=int8;
  const a:Small=Small(seed);let widened=0;
  {type Small=uint16;const b:Small=Small(seed);widened=int64(b);}
  type Pair=[2]int64;
  type Count=uint8;
  type Bytes=[Count(16)]uint8;
  const bytes:Bytes=[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0];
  const call=(v:Small):Small=>v;
  return int64(a)+widened+len(bytes)+sizeOf<Small>()+int64(call(a));
}
function result():int64{return Evaluate(1);}
`

const localAliasNominal = `
class Stamp{value:int64;pair:[2]string;}
function Run(n:int64):{text:string,value:int64,parts:[2]float64}{
  type LocalStamp=Stamp;type Phasor=complex128;type Integer=int64;
  const stamp:LocalStamp=new LocalStamp(n,["before\0🐱-012345678901234567890","tail"]);
  let copy:LocalStamp=stamp;copy.value+=1;copy.pair[0]="changed";
  const z:Phasor=Phasor(1.25,-0.0);
  const Integer=(value:int64):int64=>value+2;
  return {text:stamp.pair[0],value:Integer(n)+copy.value,parts:[real(z),imag(z)]};
}
function result():int64{return Run(1).value;}
`
