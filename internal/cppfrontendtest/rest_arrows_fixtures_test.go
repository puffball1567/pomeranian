package cppfrontendtest

import "strings"

const restArrowOperations = `
export const Gather=<T=string>(...values:Array<T>):Array<T>=>values;
export const Head=<T>(head:T,copy:T=head,...values:Array<T>):Array<T>=>[head,copy,...values];
export const Forward=<T>(...values:Array<T>):Array<T>=>Gather(...values);
export const Recurse=<T>(n:int64,...values:Array<T>):Array<T>=>{if(n==0){return Gather<T>(...values);}return Recurse(n-1,...values);};
export const Change=<T>(replacement:T,...values:Array<T>):Array<T>=>{values=arrayWrite(values,0,replacement).value;return append(values,replacement);};
export const Body=<T extends comparable>(...values:Array<T>):Array<T>=>{const saved=values;return ((unused:int64):Array<T>=>saved)(0);};
export const Matches=<T extends comparable>(needle:T,...values:Array<T>):int64=>{let count=0;for(const value of values){if(value==needle){count++;}}return count;};
export const Ignore=<T>(...values:Array<T>):void=>len(values);
export const Offset=<T extends integer=int64>(seed:T=T(1),...values:Array<T>):T=>seed;
export const Words=(head:string,...values:Array<string>):Array<string>=>[head,...values];
`

func restArrowFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import Default,* as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		main.WriteString(r.Replace(`
function Run$T(x:uint64,y:uint64):{arrays:[12]Array<$T>;metrics:[4]int64}{
 const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b,a];const gather=API.Gather<$T>;const alias=gather;const head=API.Head<$T>;
 API.Ignore<$T>();API.Ignore(...xs);alias?.(a,...xs);const nested=():Array<$T>=>alias(b,...xs);
 return {arrays:[xs,API.Gather(...xs),API.Gather<$T>(a,...[],b,...xs),Default(a,...xs),API.Head(a),head(b,a,...xs),API.Forward(...xs),API.Recurse(2,...xs),API.Change(b,...xs),API.Body(...xs),alias(),nested()],metrics:[API.Matches(a,...xs),len(API.Gather()),len(API.Words("head","tail")),API.Offset()]};
}`))
	}
	main.WriteString(`function result():int64{return len(API.Gather())==0?42:0;}`)
	return map[string]string{"operations.kirsrc": restArrowOperations, "default.kirsrc": `export default <T=string>(...values:Array<T>):Array<T>=>values;`, "api.kirsrc": `export * from "./operations.kirsrc";export {default} from "./default.kirsrc";`, "main.kirsrc": main.String()}
}
