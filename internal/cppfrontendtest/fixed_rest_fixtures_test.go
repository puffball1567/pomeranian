package cppfrontendtest

import (
	"fmt"
	"strings"
)

func fixedRestFiles() map[string]string {
	var core, main strings.Builder
	core.WriteString(`export function Gather<T=string>(...values:Array<T>):Array<T>{return values;}export const Arrow=<T=string>(...values:Array<T>):Array<T>=>values;export function Forward<T extends comparable>(xs:[3]T):Array<T>{return Gather(...xs);}export function Produce<T>(xs:[3]T):[3]T{return xs;}export function Zero<T>(xs:[0]T):[0]T{return xs;}`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&core, `export function Dispatch(...values:Array<%s>):Array<%s>{return values;}`, f.name, f.name)
	}
	main.WriteString(`import * as API from "./api.kirsrc";class Utility{static Gather<T=string>(...values:Array<T>):Array<T>{return values;}}`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		main.WriteString(r.Replace(`
function Run$T(x:uint64,y:uint64):{arrays:[13]Array<$T>;metrics:[2]int64}{
 const a:$T=$A;const b:$T=$B;const fixed:[3]$T=[a,b,a];const empty:[0]$T=[];const dynamic:Array<$T>=[b,a];const saved=API.Gather<$T>;
 const local=(...values:Array<$T>):Array<$T>=>values;
 let changed=API.Gather(...fixed);changed=arrayWrite(changed,0,b).value;
 return {arrays:[API.Gather(...fixed),API.Gather(...API.Zero(empty)),API.Gather(...[],...fixed,...[]),API.Gather(...fixed,...dynamic,b),API.Arrow(...fixed),Utility.Gather(...fixed),API.Forward(fixed),local(...fixed),API.Dispatch(...fixed),API.Dispatch(...empty),saved(...fixed),changed,API.Gather(...API.Produce(fixed))],metrics:[fixed.length,len(API.Gather(...empty))]};
}`))
	}
	main.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"core.kirsrc": core.String(), "left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`, "main.kirsrc": main.String()}
}
