package cppfrontendtest

import (
	"strings"
)

func arrayMethodCallbackFiles() map[string]string {
	files := arrayCallbackInferenceFiles()
	var core strings.Builder
	for _, f := range collectionFixtures() {
		core.WriteString(strings.NewReplacer("$T", f.name).Replace(`
export function Identity(this:string,v:$T):$T{return v;}
export function Indexed(this:string,v:$T,i:int64):$T{return v;}
export function Odd(this:string,v:$T,i:int64):boolean{return i%2!=0;}
export function Many(this:string,v:$T):Array<$T>{return [v,v];}
export function Compare(this:string,a:$T,b:$T):int64{return 0;}
export function ReverseKey(this:string,v:$T,i:int64):int64{return -i;}
export function Count(this:string,a:int64,v:$T):int64{return a+1;}
export function Last(this:string,a:$T,v:$T):$T{return v;}
`))
	}
	methods, _, _ := strings.Cut(arrayCallbackInferenceCore, "export const Arrow")
	adapter := `class Adapter{marker:int64;` + strings.ReplaceAll(methods, "export function ", "") + `}`
	replacements := strings.NewReplacer("API.Identity", "receiver.Identity", "API.Prefix<int8>", "receiver.Prefix<int8>", "API.Default", "receiver.Default", "API.Indexed", "token.Indexed", "API.Odd", "token.Odd", "API.Pair", "receiver.Pair", "API.Many", "token.Many", "API.Compare", "token.Compare", "API.ReverseKey", "receiver.ReverseKey", "API.Last", "token.Last", "API.Count", "token.Count", "API.Seed", "receiver.Seed", "API.Touch", "receiver.Touch", "API.Arrow", "receiver.Identity")
	main := strings.ReplaceAll(files["main.kirsrc"], "forEach(values,API.Touch);", `const receiver=new Adapter(7);const token="owned-environment-012345678901234567890\0🐱";forEach(values,API.Touch);`)
	main = replacements.Replace(main)
	main = strings.ReplaceAll(main, "reduceRight(values,token.Last,fallback)", "reduceRight(values,receiver.Last,fallback)")
	main = strings.ReplaceAll(main, "map(values,receiver.Identity),map(values,receiver.Identity)", "map(values,receiver.Identity),map(values,token.Identity)")
	files["main.kirsrc"] = `import {Identity,Indexed,Odd,Many,Compare,ReverseKey,Count,Last} from "./api.kirsrc";` + main + adapter
	files["core.kirsrc"] = core.String()
	return files
}
