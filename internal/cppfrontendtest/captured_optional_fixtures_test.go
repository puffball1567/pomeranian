package cppfrontendtest

import (
	"fmt"
	"strings"
)

func capturedOptionalSource() string {
	var source, classes, functions strings.Builder
	var imports []string
	for _, binding := range optionalKnownBindings() {
		imports = append(imports, binding.Name)
	}
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	for _, f := range collectionFixtures() {
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		classes.WriteString(replace.Replace(`
class Receiver$T{
 value:$T;items:Array<$T>;table:Map<string,$T>;
 observe(v:$T=this.value,copy:$T=v):void{
  Trace$T(this.value);Trace$T(arrayRead(this.items,0).value);Trace$T(mapGet(this.table,"leaf").value);Trace$T(v);Trace$T(copy);
 }
}`))
		functions.WriteString(replace.Replace(`
function Run$T(x:uint64,y:uint64):void{
 const a:$T=$A;const b:$T=$B;
 const packet:{value:$T,items:Array<$T>,table:Map<string,$T>}={value:a,items:[a,b],table:mapSet(new Map<string,$T>(),"leaf",a)};
 const f=(v:$T=packet.value,copy:$T=v):void=>{
  Trace$T(packet.value);Trace$T(arrayRead(packet.items,0).value);Trace$T(mapGet(packet.table,"leaf").value);Trace$T(v);Trace$T(copy);
 };
 f?.();f?.(b);const alias=f;alias?.(b,a);
 let original=new Receiver$T(a,packet.items,packet.table);
 const bound=original.observe;
 original.value=b;original.items=arrayWrite(original.items,0,b).value;original.table=mapSet(original.table,"leaf",b);
 bound?.();const again=bound;again?.(b);
 const relay=(v:$T=b):void=>{alias?.(v);};relay?.();
 ((v:$T=packet.value,copy:$T=v):void=>{Trace$T(v);Trace$T(copy);})?.(b);
 ((v:$T=packet.value,copy:$T=v):void=>{Trace$T(v);Trace$T(copy);})?.();
 Trace$T(original.value);Trace$T(arrayRead(original.items,0).value);Trace$T(mapGet(original.table,"leaf").value);Trace$T(packet.value);
}`))
	}
	return fmt.Sprintf(`import cpp {%s} from "output";%s%s%s function result():int64{return 0;}`, strings.Join(imports, ","), source.String(), classes.String(), functions.String())
}

func capturedOptionalObserved(a, b collectionValue) []collectionValue {
	type packet struct {
		value collectionValue
		items []collectionValue
		table map[string]collectionValue
	}
	clone := func(p packet) packet {
		out := packet{p.value, append([]collectionValue(nil), p.items...), map[string]collectionValue{}}
		for k, v := range p.table {
			out.table[k] = v
		}
		return out
	}
	originalPacket := packet{a, []collectionValue{a, b}, map[string]collectionValue{"leaf": a}}
	savedPacket := clone(originalPacket)
	var result []collectionValue
	observe := func(p packet, value, copied collectionValue) {
		result = append(result, p.value, p.items[0], p.table["leaf"], value, copied)
	}
	f := func(value, copied collectionValue) { observe(savedPacket, value, copied) }
	f(savedPacket.value, savedPacket.value)
	f(b, b)
	alias := f
	alias(b, a)
	original := clone(originalPacket)
	receiver := clone(original)
	bound := func(value, copied collectionValue) { observe(receiver, value, copied) }
	original.value, original.items[0], original.table["leaf"] = b, b, b
	bound(receiver.value, receiver.value)
	again := bound
	again(b, b)
	relay := func(value collectionValue) { alias(value, value) }
	relay(b)
	immediate := func(value, copied collectionValue) { result = append(result, value, copied) }
	immediate(b, b)
	immediate(originalPacket.value, originalPacket.value)
	result = append(result, original.value, original.items[0], original.table["leaf"], originalPacket.value)
	return result
}
