package cppfrontendtest

import (
	"fmt"
	"strings"
)

const defaultAliasHelpers = `
export function Pick<T extends comparable>(first:T,second:T=first,third:T=second):[3]T{return [first,second,third];}
export function Rows<T extends comparable>(first:Array<T>,second:Array<T>=first):Array<T>{return concat(first,second);}
export function Phantom<Z extends integer,A extends comparable=string>(value:A,extra:A=value):A{const width=sizeOf<Z>();return extra;}
export function ObserveDefaults<T extends comparable>(a:T,b:T):{rows:[12][3]T;arrays:[5]Array<T>;values:[4]T} {
  const saved=a;
  const named=Pick<T>;const alias=named;const chain=alias;
  const pure=(first:T,second:T=first,third:T=second):[3]T=>[first,second,third];
  const pureAlias=pure;
  const relay=(x:T=saved):[3]T=>chain(x);const relayAlias=relay;
  const mapped=map([a,b],(v:T):[3]T=>alias(v));
  const local=(first:T=saved,second:T=first,third:T=second):[3]T=>[first,second,third];const localAlias=local;
  const rows=[named(a),alias(a,b),chain(a,b,a),(alias)(a),(Pick<T>)(a,b),pureAlias(a),(pureAlias)(a,b),relay(),(relayAlias)(b),mapped[0],mapped[1],(localAlias)()];
  const input:Array<T>=[a,b];
  const ArrayDefault=(first:Array<T>,second:Array<T>=first):Array<T>=>concat(first,second);const arrayAlias=ArrayDefault;
  const namedArray=Rows<T>;const namedArrayAlias=namedArray;
  const Pack=(r:{items:Array<T>;pair:[2]T},s:{items:Array<T>;pair:[2]T}=r):{items:Array<T>;pair:[2]T}=>s;const packAlias=Pack;
  const record:{items:Array<T>;pair:[2]T}={items:input,pair:[a,b]};const packed=packAlias(record);
  const arrays=[arrayAlias(input),(arrayAlias)(input,[]),namedArrayAlias(input),packed.items,arrayWrite(packed.items,0,b).value];
  const bodyOnly=Phantom<int16,T>;const bodyAlias=bodyOnly;
  return {rows:rows,arrays:arrays,values:[(bodyAlias)(a),bodyAlias(a,b),packed.pair[0],packed.pair[1]]};
}
`

func defaultAliasFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";import {Pick as PickAgain} from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		shape := strings.ReplaceAll(`{rows:[12][3]T;arrays:[5]Array<T>;values:[4]T}`, "T", f.name)
		fmt.Fprintf(&main, `function Run%s(x:uint64,y:uint64):%s{const a:%s=%s;const b:%s=%s;return API.ObserveDefaults(a,b);}`, f.name, shape, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	main.WriteString(`function result():int64{const named=PickAgain<int64>;const alias=named;return alias(14)[0]+(API.Pick<int64>)(14)[1]+alias(14)[2];}`)
	return map[string]string{"core.kirsrc": defaultAliasHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": main.String()}
}
