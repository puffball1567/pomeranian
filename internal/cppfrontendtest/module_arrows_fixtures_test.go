package cppfrontendtest

import (
	"strings"
)

const moduleArrowHelpers = `
export const Identity=<T>(value:T):T=>value;
export const Defaulted=<T=string>(value:T):T=>value;
export const Copy=<T extends comparable>(values:Array<T>):Array<T>=>values;
export const Empty=<T=string>():Array<T>=>[];
export const Pair=<T extends comparable>(value:T,other:T=value):[2]T=>[value,other];
export const Choose=<T extends comparable>(flag:boolean,a:T,b:T):T=>flag?a:b;
export const Recursive=<T extends comparable>(n:int64,value:T):T=>{if(n<=0){return value;}return Recursive(n-1,value);};
export const Select=<T extends comparable>(values:Array<T>,needle:T):Array<T>=>{const expected=needle;return filter(values,(value:T):boolean=>value==expected);};
export const BodyOnly=<Z extends integer,A extends comparable=string>(value:A):A=>{const saved=value;return ((ignored:int64=0):A=>{const width=sizeOf<Z>();return saved;})();};
export const Same=<T extends comparable>(a:T,b:T):boolean=>a==b;
`

func moduleArrowFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import Default,* as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		result := strings.ReplaceAll(`{arrays:[4]Array<T>;scalars:[12]T;equal:boolean}`, "T", f.name)
		source := strings.NewReplacer("$TYPE", f.name, "$RESULT", result, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y")).Replace(`
function Run$TYPE(x:uint64,y:uint64,flag:boolean):$RESULT{
 const a:$TYPE=$A;const b:$TYPE=$B;const xs:Array<$TYPE>=[a,b,a];let copied=API.Ops.Copy(xs);copied=arrayWrite(copied,0,b).value;
 const id:(v:$TYPE)=>$TYPE=API.Ops.Identity;const typedDefault:(v:$TYPE)=>$TYPE=API.Ops.Defaulted;const pair=API.Ops.Pair<$TYPE>;
 return {arrays:[xs,copied,API.Ops.Select(xs,a),API.Ops.Empty<$TYPE>()],scalars:[API.Ops.Identity(a),Default(b),API.Anonymous(a),API.AnonymousFunction(b),API.Ops.Pair(a)[1],API.Ops.Pair(a,b)[1],API.Ops.Recursive(2,a),API.Ops.Choose(flag,a,b),id(b),API.Ops.BodyOnly<int16,$TYPE>(a),typedDefault(a),pair(a)[1]],equal:API.Ops.Same(a,a)};
}`)
		main.WriteString(source)
	}
	main.WriteString(`function result():int64{return API.Ops.Defaulted("owned")=="owned"&&len(API.Ops.Empty())==0?42:0;}`)
	return map[string]string{"operations.kirsrc": moduleArrowHelpers, "anonymous.kirsrc": `export default <T extends comparable>(value:T):T=>value;`, "anonymous_function.kirsrc": `export default function<T>(value:T):T{return value;}`, "api.kirsrc": `export * as Ops from "./operations.kirsrc";export {default as Anonymous} from "./anonymous.kirsrc";export {default as AnonymousFunction} from "./anonymous_function.kirsrc";export {default} from "./anonymous.kirsrc";`, "main.kirsrc": main.String()}
}
