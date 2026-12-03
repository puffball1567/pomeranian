package cppfrontendtest

import (
	"fmt"
	"strings"
)

const optionalSourceHelpers = `
function Emit<T extends comparable>(out:(v:T)=>void,head:T,copy:T=head,...values:Array<T>):Array<T>{out(head);out(copy);for(const v of values){out(v);}return [head,copy,...values];}
function Echo<T extends comparable>(this:T,out:(v:T)=>void,v:T=this,...values:Array<T>):Array<T>{out(this);out(v);for(const item of values){out(item);}return [this,v,...values];}
class Worker{
 base:uint64;
 Fixed<T extends comparable>(out:(v:T)=>void,head:T,copy:T=head):Array<T>{Traceuint64(this.base);out(head);out(copy);return [head,copy];}
 Rest<T extends comparable>(out:(v:T)=>void,head:T,copy:T=head,...values:Array<T>):Array<T>{Traceuint64(this.base);return Emit<T>(out,head,copy,...values);}
 static StaticRest<T extends comparable>(out:(v:T)=>void,head:T,copy:T=head,...values:Array<T>):Array<T>{return Emit<T>(out,head,copy,...values);}
 Choose(values:Array<uint64>):void{Traceuint64(this.base+uint64(100)+uint64(len(values)));}
 Choose(...values:Array<uint64>):void{Traceuint64(this.base+uint64(len(values)));}
 static StaticChoose(values:Array<uint64>):void{Traceuint64(uint64(100)+uint64(len(values)));}
 static StaticChoose(...values:Array<uint64>):void{Traceuint64(uint64(len(values)));}
}
`

func optionalSourceSource() string {
	var source strings.Builder
	var names []string
	for _, b := range optionalKnownBindings() {
		names = append(names, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(names, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	source.WriteString(optionalSourceHelpers)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`
function Observe$T(v:$T):void{Trace$T(v);}
function Pick(values:Array<$T>):void{Traceuint64(uint64(100)+uint64(len(values)));for(const v of values){Trace$T(v);}}
function Pick(...values:Array<$T>):void{Traceuint64(uint64(len(values)));for(const v of values){Trace$T(v);}}
class Slot$T{action:(v:$T)=>void;get computed():(v:$T)=>void{return this.action;}}
function Run$T(x:uint64,y:uint64):void{
 const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b];const worker=new Worker(x);type Local=Worker;
 Emit?.(Observe$T,a);Emit<$T>?.(Observe$T,b,a,...xs,b,...[]);
 Local["StaticRest"]?.(Observe$T,a,b,...xs);
 worker.Fixed?.(Observe$T,a);worker["Rest"]<$T>?.(Observe$T,b,a,...xs,b);
 a.Echo?.(Observe$T);b["Echo"]<$T>?.(Observe$T,a,...xs,b);
 const nested=():void=>worker.Rest?.(Observe$T,a,b,...xs);nested();
 Pick?.(xs);Pick?.(...xs);
 const slot=new Slot$T(Observe$T);slot.action?.(b);slot.computed?.(b);
 const missing=new Slot$T(null);missing.action?.(a);missing.computed?.(a);
}`))
	}
	source.WriteString(`function Extra(x:uint64,y:uint64):void{const w=new Worker(x);const xs:Array<uint64>=[x,y];w.Choose?.(xs);w.Choose?.(...xs);w.Choose?.();Worker.StaticChoose?.(xs);Worker.StaticChoose?.(...xs);Worker.StaticChoose?.();}function result():int64{return 0;}`)
	return source.String()
}

func optionalSourceObserved(a, b collectionValue, x uint64) []collectionValue {
	var out []collectionValue
	trace := func(values ...collectionValue) { out = append(out, values...) }
	emit := func(head, copy collectionValue, values ...collectionValue) []collectionValue {
		trace(head, copy)
		trace(values...)
		return append([]collectionValue{head, copy}, values...)
	}
	xs := []collectionValue{a, b}
	emit(a, a)
	emit(b, a, append(append([]collectionValue{}, xs...), b)...)
	emit(a, b, xs...)
	fixed := func(head, copy collectionValue) { trace(collectionToken(x)); trace(head, copy) }
	fixed(a, a)
	method := func(head, copy collectionValue, values ...collectionValue) {
		trace(collectionToken(x))
		emit(head, copy, values...)
	}
	method(b, a, append(append([]collectionValue{}, xs...), b)...)
	echo := func(receiver, v collectionValue, values ...collectionValue) []collectionValue {
		trace(receiver, v)
		trace(values...)
		return append([]collectionValue{receiver, v}, values...)
	}
	echo(a, a)
	echo(b, a, append(append([]collectionValue{}, xs...), b)...)
	nested := func() { method(a, b, xs...) }
	nested()
	fixedPick := func(values []collectionValue) { trace(collectionToken(uint64(100 + len(values)))); trace(values...) }
	restPick := func(values ...collectionValue) { trace(collectionToken(uint64(len(values)))); trace(values...) }
	fixedPick(xs)
	restPick(xs...)
	slot := func(v collectionValue) { trace(v) }
	slot(b)
	computed := func() func(collectionValue) { return slot }
	computed()(b)
	var missing func(collectionValue)
	if missing != nil {
		missing(a)
	}
	missingGetter := func() func(collectionValue) { return missing }
	if f := missingGetter(); f != nil {
		f(a)
	}
	return out
}
