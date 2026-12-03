package cppfrontendtest

import (
	"fmt"
	"strings"
)

func arrayCallbackOverloadFiles() map[string]string {
	files := arrayCallbackInferenceFiles()
	var core, adapter strings.Builder
	adapter.WriteString(`class Adapter{marker:int64;
 static Prefix<P,T>(v:T):T{return v;}
 static Default<T=uint8>(v:T):T{return v;}
 static Identity<T>(v:T):T{return v;}
`)
	for _, f := range collectionFixtures() {
		core.WriteString(strings.NewReplacer("$T", f.name).Replace(`
export function Identity(v:$T):$T{return v;}
export function Indexed(v:$T,i:int64):$T{return v;}
export function Odd(v:$T,i:int64):boolean{return i%2!=0;}
export function Pair(v:$T):[2]$T{return [v,v];}
export function Many(v:$T):Array<$T>{return [v,v];}
export function Compare(a:$T,b:$T):int64{return 0;}
export function ReverseKey(v:$T,i:int64):int64{return -i;}
export function Count(a:int64,v:$T):int64{return a+1;}
export function Seed(a:uint8,v:$T):uint8{return a;}
export function Touch(v:$T):void{}
`))
		fmt.Fprintf(&adapter, "static Last(a:%s,v:%s):%s{return v;}\n", f.name, f.name, f.name)
	}
	// Unrelated function/aggregate and invalid-index overloads must not supply
	// context or become a candidate merely because their name is shared.
	core.WriteString(`export function Identity(v:[2]int64):[2]int64{return v;}
export function Identity(v:(n:int64)=>int64):(n:int64)=>int64{return v;}
export function Indexed(v:int64,i:uint8):int64{return v;}
`)
	adapter.WriteString("}\n")
	files["core.kirsrc"] = core.String() + `export default Identity;`
	files["left.kirsrc"] += `export {default} from "./core.kirsrc";`
	files["api.kirsrc"] += `export {default} from "./left.kirsrc";`
	files["main.kirsrc"] = `import Copy,{Odd as Predicate} from "./api.kirsrc";` + strings.NewReplacer("API.Identity", "Copy", "API.Odd", "Predicate", "API.Prefix<int8>", "Adapter.Prefix<int8>", "API.Default", "Adapter.Default", "API.Arrow", "Adapter.Identity", "API.Last", "Adapter.Last").Replace(files["main.kirsrc"]) + adapter.String()
	return files
}
