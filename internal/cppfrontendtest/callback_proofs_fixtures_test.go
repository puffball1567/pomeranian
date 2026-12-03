package cppfrontendtest

import (
	"fmt"
	"strings"
)

const callbackProofHelpers = `
export function Identity<T extends comparable>(v:T):T{return v;}
export function Last<T extends comparable>(a:T,v:T):T{return v;}
export function Twin<T extends comparable>(v:T):[2]T{return [v,v];}
export function ObserveProofs<T extends comparable>(a:T,b:T,flag:boolean):{arrays:[11]Array<T>;values:[6]T;metrics:[5]int64;original:(v:T)=>T;copied:(v:T)=>T} {
  const xs:Array<T>=[a,b,a,b];
  const predicate=(v:T,i:int64):boolean=>i%2==0;const alias=predicate;
  const other=(v:T,i:int64):boolean=>i%2!=0;
  const selected=flag?alias:other;
  const maybe:(v:T,i:int64)=>boolean=flag?alias:null;
  const chosen=maybe??other;
  const id=Identity<T>;const idAlias=id;
  const twin=Twin<T>;const twinAlias=twin;
  const key=(v:T,i:int64):int64=>-i;
  const compare=(left:T,right:T):int64=>0;
  const forward=():Array<T>=>filter(xs,alias);
  const wrapped=():Array<T>=>{const inner=():Array<T>=>forward();return inner();};
  const deep=wrapped;
  const nestedChoice=():Array<T>=>filter(xs,chosen);
  const empty:[0]T=[];
  const arrays=[filter(xs,alias),filter(xs,selected),filter(xs,chosen),map(xs,idAlias),flatMap(xs,twinAlias),toSortedBy(xs,key),toSorted(xs,compare),forward(),deep(),nestedChoice(),filter(empty,alias)];
  const fold=Last<T>;const never=(v:T):boolean=>false;
  const values=[reduce(xs,fold,a),reduceRight(xs,fold,a),find(xs,alias).value,findLast(xs,alias).value,findOr(xs,never,b),findLastOr(xs,never,b)];
  const metrics=[every(xs,alias)?int64(1):int64(0),some(xs,alias)?int64(1):int64(0),findIndex(xs,alias),findLastIndex(xs,alias),countIf(xs,alias)];
  return {arrays:arrays,values:values,metrics:metrics,original:id,copied:idAlias};
}
`

func callbackProofFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";`)
	shape := `{arrays:[11]Array<T>;values:[6]T;metrics:[5]int64;original:(v:T)=>T;copied:(v:T)=>T}`
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&main, `function Run%s(x:uint64,y:uint64,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.ObserveProofs(a,b,flag);}`, f.name, strings.ReplaceAll(shape, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	main.WriteString(`function result():int64{const xs:Array<int64>=[20,22];const identity=API.Identity<int64>;const copied=identity;return reduce(map(xs,copied),(a:int64,v:int64):int64=>a+v,0);}`)
	return map[string]string{"core.kirsrc": callbackProofHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": main.String()}
}
