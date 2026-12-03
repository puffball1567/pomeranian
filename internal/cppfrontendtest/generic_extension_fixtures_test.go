package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericExtensionHelpers = `
function Echo<T extends comparable>(this:T,v:T=this,copy:T=v):Array<T>{return [this,v,copy];}
function Grow<T extends comparable>(this:Array<T>,v:T,...values:Array<T>):Array<T>{return [...this,v,...values];}
function Copy<T extends comparable>(this:Array<T>,v:T=arrayRead(this,0).value):Array<T>{return [...this,v];}
function Read<T extends comparable>(this:{left:T,right:T},v:T=this.left):T{return v;}
function Pass<U extends integer=uint16,T=string>(this:uint64,v:T):T{const width=sizeOf<U>();return v;}
function Relay<T extends comparable>(a:T,b:T):Array<T>{
 const method=a.Echo;const alias=method;const value=b;const nested=(v:T=value):Array<T>=>alias(v);return nested();
}
`

func genericExtensionSource() string {
	var source strings.Builder
	var names []string
	for _, binding := range optionalKnownBindings() {
		names = append(names, binding.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(names, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	source.WriteString(genericExtensionHelpers)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`
function Run$T(x:uint64,y:uint64):void{
 const a:$T=$A;const b:$T=$B;
 for(const v of a.Echo()){Trace$T(v);}for(const v of b.Echo(a)){Trace$T(v);}
 for(const v of a["Echo"]<$T>(b,a)){Trace$T(v);}
 let original=a;const saved=original.Echo;const alias=saved;original=b;
 alias?.(b);for(const v of alias(b)){Trace$T(v);}
 const typed:(v:$T,copy:$T)=>Array<$T>=b.Echo;
 typed?.(a,b);for(const v of typed(a,b)){Trace$T(v);}
 let xs:Array<$T>=[a,b];for(const v of xs.Grow(a,...xs,b,...[])){Trace$T(v);}
 const copied=xs.Copy;xs=arrayWrite(xs,0,b).value;const packed=copied();for(const v of packed){Trace$T(v);}
 let changed=packed;changed=arrayWrite(changed,0,b).value;
 Trace$T(arrayRead(packed,0).value);Trace$T(arrayRead(changed,0).value);Trace$T(arrayRead(xs,0).value);
 const record:{left:$T,right:$T}={left:a,right:b};Trace$T(record.Read());Trace$T(record.Read(b));
 const read=record.Read;read?.();Trace$T(read());
 for(const v of Relay(a,b)){Trace$T(v);}
 Trace$T(x.Pass<uint32,$T>(a));const pass:(v:$T)=>$T=x.Pass;Trace$T(pass(b));
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return source.String()
}

func genericExtensionObserved(a, b collectionValue) []collectionValue {
	var out []collectionValue
	trace := func(v ...collectionValue) { out = append(out, v...) }
	echo := func(receiver, v, copy collectionValue) []collectionValue { return []collectionValue{receiver, v, copy} }
	trace(echo(a, a, a)...)
	trace(echo(b, a, a)...)
	trace(echo(a, b, a)...)
	original := a
	snapshot := original
	saved := func(v, copy collectionValue) []collectionValue { return echo(snapshot, v, copy) }
	alias := saved
	original = b
	trace(alias(b, b)...)
	typed := func(v, copy collectionValue) []collectionValue { return echo(b, v, copy) }
	trace(typed(a, b)...)
	xs := []collectionValue{a, b}
	grow := func(receiver []collectionValue, v collectionValue, values ...collectionValue) []collectionValue {
		return append(append(append([]collectionValue{}, receiver...), v), values...)
	}
	trace(grow(xs, a, append(append([]collectionValue{}, xs...), b)...)...)
	copyReceiver := append([]collectionValue{}, xs...)
	copied := func() []collectionValue { return append(append([]collectionValue{}, copyReceiver...), copyReceiver[0]) }
	xs[0] = b
	packed := copied()
	trace(packed...)
	changed := append([]collectionValue{}, packed...)
	changed[0] = b
	trace(packed[0], changed[0], xs[0])
	type pair struct{ left, right collectionValue }
	record := pair{a, b}
	read := func(v collectionValue) collectionValue { return v }
	trace(read(record.left), read(b))
	snapshotRecord := record
	trace(read(snapshotRecord.left))
	relay := func(a, b collectionValue) []collectionValue {
		method := func(v collectionValue) []collectionValue { return echo(a, v, v) }
		alias := method
		nested := func() []collectionValue { return alias(b) }
		return nested()
	}
	trace(relay(a, b)...)
	pass := func(v collectionValue) collectionValue { return v }
	trace(pass(a), pass(b))
	return out
}
