package cppfrontendtest

import (
	"fmt"
	"strings"
)

func tupleAliasFiles() map[string]string {
	var types, core, api, main strings.Builder
	core.WriteString(`
function Local<T extends comparable>(left:T,right:T):[T,T,]{
  type LocalPair=[T,T,];
  const pair:LocalPair=[left,right];
  {type LocalPair=[string,T,];const inner:LocalPair=["local",left];}
  return pair;
}
`)
	main.WriteString(`import * as API from "./api.kirsrc";`)
	for _, fixture := range collectionFixtures() {
		name, typ := fixture.name, fixture.name
		fmt.Fprintf(&types, `
export type Pair%s=[string,Element%s,];
export type Rows%s=Array<Pair%s>;
export type Handler%s=(left:Element%s,right:Element%s)=>Pair%s;
export type Nested%s=[Pair%s,{items:[2]Element%s},];
type Element%s=%s;
`, name, name, name, name, name, name, name, name, name, name, name, name, typ)
		fmt.Fprintf(&core, `
import {Pair%s as Selected%s,Rows%s,Handler%s,Nested%s} from "./types.kirsrc";
export type Observation%s={
  pair:Selected%s,saved:Rows%s,changed:Rows%s,called:Selected%s,
  nested:Nested%s,local:[%s,%s],table:Map<string,%s>
};
export function Observe%s(a:%s,b:%s):Observation%s{
  const pair:Selected%s=["first",a];
  let rows:Rows%s=[pair,["second",b]];
  const saved=rows;
  rows=arrayWrite(rows,0,["changed",b]).value;
  const handler:Handler%s=(left:%s,right:%s):Selected%s=>["call",right];
  const nested:Nested%s=[pair,{items:[a,b]}];
  return {pair,saved,changed:rows,called:handler(a,b),nested,local:Local(a,b),table:mapFromPairs(saved)};
}
`, name, name, name, name, name,
			name, name, name, name, name, name, typ, typ, typ,
			name, typ, typ, name, name, name,
			name, typ, typ, name, name)
		fmt.Fprintf(&api, `export {Observe%s,Observation%s} from "./core.kirsrc";
export {Pair%s as PublicPair%s} from "./types.kirsrc";
`, name, name, name, name)
		a := strings.ReplaceAll(fixture.items[0], "seed", "x")
		b := strings.ReplaceAll(fixture.items[0], "seed", "y")
		fmt.Fprintf(&main, `function Run%s(x:uint64,y:uint64):API.Observation%s{
  const a:%s=%s;const b:%s=%s;
  const named:API.PublicPair%s=["named",a];
  return API.Observe%s(named[1],b);
}
`, name, name, typ, a, typ, b, name, name)
	}
	main.WriteString(`function result():int64{return 42;}`)
	return map[string]string{
		"types.kirsrc": types.String(), "core.kirsrc": core.String(),
		"api.kirsrc": api.String(), "main.kirsrc": main.String(),
	}
}

const tupleAliasEffects = `
type Pair=[int64,boolean,];
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Make(n:int64):Pair{Mark(1);return [n,n>=0];}
class Counter{
  value:int64;
  constructor(n:int64){this.value=n;}
  get snapshot():[int64,boolean,]{Mark(2);return [this.value,true];}
  Read():Pair{Mark(3);return [this.value,true];}
}
function Observe(n:int64):[5]int64{
  Reset();
  const [first,positive]=Make(n);
  const object=new Counter(n);
  const snapshot=object.snapshot;
  const [second,valid]=object.Read();
  return [int64(Trace()),first,positive?1:0,snapshot[0]+second,valid?1:0];
}
function result():int64{return 42;}
`

const tupleAliasFreestanding = `
type Pair=[int64,boolean,];
function Evaluate(n:int64):int64{
  const pair:Pair=[n,true];
  return pair[0]+(pair[1]?1:0);
}
function result():int64{return Evaluate(41);}
`
