package cppfrontendtest

import (
	"fmt"
	"strings"
)

var typeDefaultArrayFields = []string{"partial", "inferred", "empty", "optional", "rest0", "restspread", "restinferred", "defaulted", "forward", "chain"}

func typeParameterDefaultFiles() map[string]string {
	var helpers, root strings.Builder
	helpers.WriteString(`type Word=int16;type Packet={words:[2]string,code:int64};
export function AliasEmpty<T=Word>():Array<T>{return [];}
export function PacketCopy<T=Packet>(value:T):T{return value;}
export function Common<T=boolean>(value:T):T{return value;}
export function CommonCollect<T=boolean>(...values:Array<T>):Array<T>{return values;}
export function First<T=int64,U=boolean>(value:T,tag:U):T{return value;}
export default Common;`)
	root.WriteString(`import * as API from "./api.kirsrc";type Word=int64;`)
	root.WriteString(strings.Replace(dynamicCollectionSource(), dynamicCollectionEffectsSource, "", 1))
	for i, f := range collectionFixtures() {
		for _, item := range []struct{ name, suffix string }{
			{"Copy", `(value:T):T{return value;}`},
			{"Empty", `():Array<T>{return [];}`},
			{"Collect", `(...values:Array<T>):Array<T>{return values;}`},
			{"Optional", `(values:Array<T>=[]):Array<T>{return values;}`},
			{"Recur", `(values:Array<T>,n:int64):Array<T>{if(n<=0){return values;}return RecurTYPE(values,n-1);}`},
		} {
			fmt.Fprintf(&helpers, "export function %s%s<T=%s>%s\n", item.name, f.name, f.name, strings.ReplaceAll(item.suffix, "TYPE", f.name))
		}
		fmt.Fprintf(&helpers, "export function Array%s<T=%s,U=Array<T>>(values:U):U{return values;}\n", f.name, f.name)
		fmt.Fprintf(&helpers, "export function Pair%s<T=%s,U=[2]T>(values:U):U{return values;}\n", f.name, f.name)
		fmt.Fprintf(&helpers, "export function Chain%s<T=%s,U=T,V=Array<U>>(values:V):V{return values;}\n", f.name, f.name)
		fmt.Fprintf(&helpers, "export function Same%s<T extends comparable=%s>(a:T,b:T):boolean{return a==b;}\n", f.name, f.name)
		fmt.Fprintf(&root, "function Ref%s(seed:uint64,n:uint32):{copied:%s,context:%s,pair:[2]%s,", f.name, f.name, f.name, f.name)
		for _, field := range typeDefaultArrayFields {
			fmt.Fprintf(&root, "%s:Array<%s>,", field, f.name)
		}
		root.WriteString("equal:boolean")
		if i < 8 {
			fmt.Fprintf(&helpers, "export function Add%s<T extends integer=%s>(a:T,b:T):T{return a+b;}\n", f.name, f.name)
			fmt.Fprintf(&root, ",sum:%s", f.name)
		}
		fmt.Fprintf(&root, `}{const value:%s=%s;const xs=Make%s(seed,n);const copy=API.Ops.Copy%s;const context:(v:%s)=>%s=API.Ops.Common;const same=API.Ops.Same%s;return {copied:copy(value),context:context(value),pair:API.Ops.Pair%s<%s>([value,value]),`, f.name, f.items[0], f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		for _, item := range []struct{ field, call string }{
			{"partial", "Array%s<%s>(xs)"}, {"inferred", "Array%s(xs)"},
			{"empty", "Empty%s()"}, {"optional", "Optional%s()"},
			{"rest0", "Collect%s()"}, {"restspread", "Collect%s(...[],...[])"},
			{"restinferred", "CommonCollect(...xs)"}, {"defaulted", "Optional%s<%s>(xs)"},
			{"forward", "Recur%s(xs,2)"}, {"chain", "Chain%s<%s>(xs)"},
		} {
			call := strings.Replace(item.call, "%s", f.name, 1)
			call = strings.Replace(call, "%s", f.name, 1)
			fmt.Fprintf(&root, "%s:API.Ops.%s,", item.field, call)
		}
		root.WriteString("equal:same(value,value)")
		if i < 8 {
			fmt.Fprintf(&root, ",sum:(API.Ops.Add%s)(value,value)", f.name)
		}
		root.WriteString("};}\n")
	}
	root.WriteString(`type Packet={words:[2]string,code:int64};
function Score(n:int64):int64{const pair:[2]string=["a\0🐱","owned-012345678901234567890"];const original:Packet={words:pair,code:n%31};const copy=API.Ops.PacketCopy;let changed=copy(original);changed.words[0]="changed";const empty:()=>Array<int16>=API.Ops.AliasEmpty;const inferred:(v:int64)=>int64=API.Ops.default;const partial=API.Ops.First<int64>;return original.code+len(original.words[0])+len(original.words[1])+len(changed.words[0])+len(empty())+inferred(3)+partial(4,true);}
function result():int64{return Score(1);}`)
	return map[string]string{"helpers.kirsrc": helpers.String(), "api.kirsrc": `export * as Ops from "./helpers.kirsrc";`, "main.kirsrc": root.String()}
}
