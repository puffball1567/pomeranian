package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericOptionalHelpers = `
export function Visit<T extends comparable>(output:(v:T)=>void,first:T,second:T=first):Array<T>{output(first);output(second);return [first,second];}
export function Forward<Unused extends integer,U extends comparable>(out:(v:U)=>void,a:U,b:U):void{
 const output=out;const head=a;const other=b;
 const width=sizeOf<Unused>();
 Visit?.(output,head);Visit<U>?.(output,other,head);
 const selected:(out:(v:U)=>void,a:U,b:U)=>Array<U>=Visit;
 selected?.(output,other);const alias=selected;alias?.(output,head,other);
 const packet:{value:U,items:Array<U>,table:Map<string,U>}={value:head,items:[head,other],table:mapSet(new Map<string,U>(),"leaf",head)};
 const local=(v:U=packet.value,copy:U=v):Array<U>=>{
  output(packet.value);output(arrayRead(packet.items,0).value);output(mapGet(packet.table,"leaf").value);output(v);output(copy);return [v,copy];
 };
 local?.();local?.(other);const saved=local;saved?.(other,head);
 const relay=(v:U=other):void=>{saved?.(v);};relay?.();
 ((v:U=head,copy:U=v):void=>{output(v);output(copy);})?.();
 {const Visit=0;alias?.(output,other);}
 const noCapture=(v:U,copy:U=v):void=>{};noCapture?.(head);
}
`

func genericOptionalFiles() map[string]string {
	var core, main strings.Builder
	core.WriteString(genericOptionalHelpers)
	var imports []string
	for _, b := range optionalKnownBindings() {
		imports = append(imports, b.Name)
	}
	fmt.Fprintf(&main, `import cpp {%s} from "output";import {Calls} from "./api.kirsrc";`, strings.Join(imports, ","))
	main.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	for _, f := range collectionFixtures() {
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		core.WriteString(replace.Replace(`export function Auto$T<Z extends integer=int16,T extends comparable=$T>(output:(v:T)=>void,first:T,second:T=first):void{const width=sizeOf<Z>();output(first);output(second);}`))
		main.WriteString(replace.Replace(`
function Run$T(x:uint64,y:uint64):void{
 const a:$T=$A;const b:$T=$B;
 Calls.Visit?.(Observe$T,a);Calls.Visit<$T>?.(Observe$T,b,a);
 Calls.Forward<int16,$T>(Observe$T,a,b);
 Calls.Auto$T?.(Observe$T,a);Calls.Auto$T<uint32>?.(Observe$T,b);
 const saved=Calls.Auto$T<uint16>;saved?.(Observe$T,b,a);
}
function Observe$T(v:$T):void{Trace$T(v);}`))
	}
	main.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"core.kirsrc": core.String(), "api.kirsrc": `export * as Calls from "./core.kirsrc";`, "main.kirsrc": main.String()}
}

func genericOptionalObserved(a, b collectionValue) []collectionValue {
	var observed []collectionValue
	visit := func(first, second collectionValue) []collectionValue {
		observed = append(observed, first, second)
		return []collectionValue{first, second}
	}
	visit(a, a)
	visit(b, a)
	forward := func(head, other collectionValue) {
		visit(head, head)
		visit(other, head)
		selected := visit
		selected(other, other)
		alias := selected
		alias(head, other)
		packet := struct {
			value collectionValue
			items []collectionValue
			table map[string]collectionValue
		}{head, []collectionValue{head, other}, map[string]collectionValue{"leaf": head}}
		local := func(v, copy collectionValue) []collectionValue {
			observed = append(observed, packet.value, packet.items[0], packet.table["leaf"], v, copy)
			return []collectionValue{v, copy}
		}
		local(packet.value, packet.value)
		local(other, other)
		saved := local
		saved(other, head)
		relay := func(v collectionValue) { saved(v, v) }
		relay(other)
		immediate := func(v, copy collectionValue) { observed = append(observed, v, copy) }
		immediate(head, head)
		alias(other, other)
	}
	forward(a, b)
	auto := visit
	auto(a, a)
	auto(b, b)
	saved := auto
	saved(b, a)
	return observed
}
