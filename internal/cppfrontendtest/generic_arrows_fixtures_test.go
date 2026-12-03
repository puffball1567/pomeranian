package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericArrowsHelpers = `
export function BodyOnly<Z extends integer,A extends comparable=string>(value:A):A {
  const saved=value;
  return ((ignored:int64=0):A=>{const width=sizeOf<Z>();return saved;})();
}
export function ObserveArrows<T extends comparable>(a:T,b:T,mask:uint64,flag:boolean):{arrays:[10]Array<T>;fixed:[4]T;scalars:[5]T} {
  const xs:[4]T=[a,b,b,a]; const owning:Array<T>=[a,b,b,a];
  const savedMask=mask; const needle=a; const choose=flag;
  const predicate=(v:T,i:int64):boolean=>(savedMask&(uint64(1)<<uint64(i)))!=0;
  const alias=predicate;
  const selected=filter(xs,alias);
  const dynamic=filter(owning,alias);
  const mapped=map(xs,(v:T):T=>v);
  const dynamicMapped=map(owning,(v:T):T=>v);
  const direct=((v:T):T=>v)(a);
  const defaulted=((v:T=needle):T=>v)();
  const local=(v:T=needle):T=>v; const localAlias=local;
  const base=(v:T):T=>((w:T):T=>w)(v); const baseAlias=base;
  const keep=(v:T):boolean=>v==needle;
  const nested=(v:T):boolean=>keep(v);
  const nestedSelected=filter(xs,nested);
  const absent:(v:T)=>boolean=null;
  const fallback=filter(xs,absent??((v:T):boolean=>true));
  const conditional=filter(xs,flag?((v:T):boolean=>true):((v:T):boolean=>false));
  const empty:[0]T=[];
  const emptyResult=filter(empty,(v:T):boolean=>true);
  const single=filter([a],(v:T):boolean=>choose);
  const fixedFlat=flatMap(xs,(v:T):Array<T>=>[v,needle]);
  const dynamicFlat=flatMap(owning,(v:T):[2]T=>[v,needle]);
  return {arrays:[selected,dynamic,dynamicMapped,nestedSelected,fallback,conditional,emptyResult,single,fixedFlat,dynamicFlat],fixed:mapped,scalars:[direct,defaulted,localAlias(),baseAlias(a),BodyOnly<int16,T>(a)]};
}
`

func genericArrowsFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		result := strings.ReplaceAll(`{arrays:[10]Array<T>;fixed:[4]T;scalars:[5]T}`, "T", f.name)
		fmt.Fprintf(&main, `function Run%s(x:uint64,y:uint64,mask:uint64,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.ObserveArrows(a,b,mask,flag);}`, f.name, result, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	main.WriteString(`function result():int64{return API.BodyOnly<int16>("owned")=="owned"?42:0;}`)
	return map[string]string{"core.kirsrc": genericArrowsHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": main.String()}
}
