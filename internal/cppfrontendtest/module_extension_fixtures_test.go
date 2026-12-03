package cppfrontendtest

import (
	"fmt"
	"strings"
)

func moduleExtensionFiles(lists bool) map[string]string {
	core := `
import cpp {Traceuint64} from "output";
function Seed():uint64{return uint64(7);}
function Hidden<T extends comparable>(this:T,out:(v:T)=>void,v:T=this):Array<T>{out(this);out(v);return [this,v];}
function Echo<T extends comparable>(this:T,out:(v:T)=>void,v:T=this):Array<T>{return this.Hidden<T>(out,v);}
function Rest<T extends comparable>(this:Array<T>,out:(v:T)=>void,...values:Array<T>):Array<T>{for(const v of this){out(v);}for(const v of values){out(v);}return concat(this,values);}
function Pick(this:uint64,values:Array<uint64>):uint64{return this+uint64(100)+uint64(len(values));}
function Pick(this:uint64,...values:Array<uint64>):uint64{return this+uint64(len(values));}
function Select(this:uint64,v:uint64=Seed()):uint64{return this+v;}
function Select(this:uint64,v:boolean):uint64{return this+(v?uint64(1):uint64(0));}
function Pass<U extends integer=uint16,T extends comparable=string>(this:uint64,out:(v:T)=>void,v:T):T{Traceuint64(this+Seed());Traceuint64(uint64(sizeOf<U>()));out(v);return v;}
`
	if lists {
		core += `export {Echo,Rest,Pick,Select,Pass};export default Echo;`
	} else {
		for _, name := range []string{"Echo", "Rest", "Pick", "Select", "Pass"} {
			core = strings.ReplaceAll(core, "function "+name+"(", "export function "+name+"(")
			core = strings.ReplaceAll(core, "function "+name+"<", "export function "+name+"<")
		}
		core += `export default Echo;`
	}
	other := `export function Echo<T extends comparable>(this:T,out:(v:T)=>void,v:T=this):Array<T>{out(v);out(this);return [v,this];}`
	api := `export * from "./left.kirsrc";export * from "./right.kirsrc";export {Echo as EchoAlias,Rest as RestAlias,Pick as PickAlias,Select as SelectAlias,Pass as PassAlias} from "./core.kirsrc";export {Echo as OtherAlias} from "./other.kirsrc";import Def from "./core.kirsrc";export default Def;`
	var main strings.Builder
	main.WriteString(`import DefaultEcho,{EchoAlias,RestAlias,PickAlias,SelectAlias,PassAlias,OtherAlias} from "./api.kirsrc";import * as API from "./api.kirsrc";`)
	var names []string
	for _, b := range optionalKnownBindings() {
		names = append(names, b.Name)
	}
	fmt.Fprintf(&main, `import cpp {%s} from "output";`, strings.Join(names, ","))
	main.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		main.WriteString(r.Replace(`
function Observe$T(v:$T):void{Trace$T(v);}
class Local$T{get EchoAlias():(v:$T)=>void{return Observe$T;}}
function Run$T(x:uint64,y:uint64):void{
 const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b];
 a.EchoAlias(Observe$T);b.DefaultEcho<$T>(Observe$T,a);a.OtherAlias(Observe$T,b);
 a.EchoAlias?.(Observe$T,b);API.Echo(a,Observe$T,b);
 const saved=a.EchoAlias;const alias=saved;alias(Observe$T,b);
 xs.RestAlias(Observe$T,a,...xs,b,...[]);xs.RestAlias?.(Observe$T,b,...xs);
 const nested=():void=>{b.EchoAlias(Observe$T,a);};nested();
 const field:{EchoAlias:(v:$T)=>void}={EchoAlias:Observe$T};field.EchoAlias?.(b);new Local$T().EchoAlias?.(a);
 x.PassAlias<uint32,$T>(Observe$T,a);const pass:(out:(v:$T)=>void,v:$T)=>$T=x.PassAlias;pass(Observe$T,b);
}
`))
	}
	main.WriteString(`function Extra(x:uint64,y:uint64):void{const xs:Array<uint64>=[x,y];Traceuint64(x.PickAlias(xs));Traceuint64(x.PickAlias(...xs));Traceuint64(x.PickAlias());Traceuint64(x.SelectAlias());Traceuint64(x.SelectAlias(true));const selected:(v:uint64)=>uint64=x.SelectAlias;Traceuint64(selected());const fixed:(xs:Array<uint64>)=>uint64=x.PickAlias;Traceuint64(fixed(xs));x.SelectAlias?.();x.PickAlias?.(...xs);}function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": main.String(), "core.kirsrc": core, "other.kirsrc": other, "left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": api}
}

func moduleExtensionObserved(a, b collectionValue, x uint64) []collectionValue {
	var out []collectionValue
	trace := func(values ...collectionValue) { out = append(out, values...) }
	echo := func(receiver, v collectionValue) []collectionValue {
		trace(receiver, v)
		return []collectionValue{receiver, v}
	}
	other := func(receiver, v collectionValue) []collectionValue {
		trace(v, receiver)
		return []collectionValue{v, receiver}
	}
	echo(a, a)
	echo(b, a)
	other(a, b)
	echo(a, b)
	echo(a, b)
	savedReceiver := a
	saved := func(v collectionValue) { echo(savedReceiver, v) }
	alias := saved
	alias(b)
	xs := []collectionValue{a, b}
	rest := func(receiver []collectionValue, values ...collectionValue) []collectionValue {
		trace(receiver...)
		trace(values...)
		return append(append([]collectionValue{}, receiver...), values...)
	}
	rest(xs, append(append([]collectionValue{a}, xs...), b)...)
	rest(xs, append([]collectionValue{b}, xs...)...)
	nested := func() { echo(b, a) }
	nested()
	field := func(v collectionValue) { trace(v) }
	field(b)
	getter := func() func(collectionValue) { return field }
	getter()(a)
	pass := func(width uint64, v collectionValue) collectionValue {
		trace(collectionToken(x+7), collectionToken(width), v)
		return v
	}
	pass(4, a)
	pass(2, b)
	return out
}
