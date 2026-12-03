package cppfrontendtest

import "strings"

const localRestHelpers = `
export function Observe<T extends comparable>(a:T,b:T):{arrays:[12]Array<T>;metrics:[3]int64}{
 const original:Array<T>=[a,b,a];const fixed:[2]T=[a,b];const saved=a;const chosen=b;
 const captured=(copy:T=saved,...tail:Array<T>):Array<T>=>[saved,copy,...tail];const alias=captured;
 const plain=(...tail:Array<T>):Array<T>=>tail;
 const defaultHead=(value:T=saved,...tail:Array<T>):Array<T>=>[value,...tail];
 const both=(head:T=saved,...tail:Array<T>):Array<T>=>[...original,head,...tail];
 const nested=():Array<T>=>alias(chosen,...original);
 alias?.(b,...original);((...tail:Array<T>):Array<T>=>[saved,...tail])?.(a,b);
 let shadow:Array<T>=[];{const saved=b;shadow=alias();}
 let changed=plain(...original);changed=arrayWrite(changed,0,b).value;changed=append(changed,b);
 return {arrays:[original,plain(...fixed),captured(),alias(b,...original),defaultHead(),defaultHead(b,...original),((...tail:Array<T>):Array<T>=>[saved,...tail])(a,b),both(),both(b,...original),nested(),shadow,changed],metrics:[len(plain()),len(captured()),original.length]};
}
`

func localRestFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		main.WriteString(r.Replace(`function Run$T(x:uint64,y:uint64):{arrays:[12]Array<$T>;metrics:[3]int64}{const a:$T=$A;const b:$T=$B;return API.Observe(a,b);}`))
	}
	main.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"core.kirsrc": localRestHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": main.String()}
}
