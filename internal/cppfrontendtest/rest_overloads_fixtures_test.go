package cppfrontendtest

import (
	"fmt"
	"strings"
)

var restOverloadFields = []string{"empty", "direct", "spread", "mixed", "choose", "fixed", "reversed", "callback", "original", "changed"}

func restOverloadFiles() map[string]string {
	var core, root strings.Builder
	core.WriteString(`import {Seed} from "./settings.kirsrc";function Flag():boolean{return Seed==7;}`)
	constructors := strings.Replace(dynamicCollectionSource(), dynamicCollectionEffectsSource, "", 1)
	core.WriteString(strings.ReplaceAll(constructors, "function Make", "function Input"))
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&core, `export function Gather(head:%s,...values:Array<%s>):Array<%s>{return [head,...values];}
export function ChooseRest(...values:Array<%s>):Array<%s>{return values;}
export function Hybrid(values:Array<%s>):Array<%s>{return values;}
export function Hybrid(...values:Array<%s>):Array<%s>{return toReversed(values);}
export function Make%s(seed:uint64,n:uint32):Array<%s>{return Input%s(seed,n);}
`, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		// Constructors are private; the wrapper is the source API.
		fmt.Fprintf(&root, "function Ref%s(seed:uint64,n:uint32):{", f.name)
		for _, field := range restOverloadFields {
			fmt.Fprintf(&root, "%s:Array<%s>,", field, f.name)
		}
		fmt.Fprintf(&root, `}{const head:%s=%s;const tail:%s=%s;const xs=API.Make%s(seed,n);const fixed=API.Hybrid(xs);const callback:(values:Array<%s>)=>Array<%s>=API.Hybrid;const copied=callback(xs);return {empty:API.Gather(head),direct:API.Gather(head,head,tail),spread:API.Gather(head,...xs),mixed:API.Gather(head,...[],tail,...xs,head),choose:API.ChooseRest(...xs),fixed,reversed:API.Hybrid(...xs),callback:copied,original:xs,changed:arrayWrite(copied,0,tail).value};}
`, f.name, f.items[0], f.name, f.items[4], f.name, f.name, f.name)
	}
	// Keep one private constructor definition under each wrapper.
	helpers := core.String()
	helpers += `export function Defaults(flag:boolean=Flag(),...values:Array<string>):Array<string>{return flag?["default",...values]:values;}
export function Defaults(n:int64,...values:Array<int64>):Array<int64>{return [n,...values];}
export default Hybrid;`
	main := `import DefaultHybrid,* as API from "./api/index.kirsrc";const Seed:int64=99;function Flag():boolean{return false;}` + root.String() + restOverloadScoreSource
	return map[string]string{
		"settings.kirsrc": `export const Seed:int64=7;`, "core.kirsrc": helpers,
		"api/left.kirsrc": `export * from "../core.kirsrc";`, "api/right.kirsrc": `export * from ".././core.kirsrc";`,
		"api/index.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";export {default} from "../core.kirsrc";`, "main.kirsrc": main,
	}
}

const restOverloadScoreSource = `function Score(n:int64):int64{const words:Array<string>=["a\0🐱","owned-012345678901234567890"];const copy=DefaultHybrid(words);const changed=arrayWrite(copy,0,"changed").value;const reversed=API.Hybrid(...words);const defaults=API.Defaults();const numbers=API.Defaults(n%31);return n%31+len(arrayRead(words,0).value)+len(arrayRead(copy,0).value)+len(arrayRead(changed,0).value)+len(arrayRead(reversed,0).value)+len(arrayRead(defaults,0).value)+len(numbers)+len(API.Gather("head",...words))+len(API.ChooseRest(...words));}function result():int64{return Score(1);}`
