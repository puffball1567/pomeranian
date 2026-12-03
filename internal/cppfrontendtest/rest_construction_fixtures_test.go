package cppfrontendtest

import (
	"fmt"
	"strings"
)

func restConstructionSource() string {
	var source strings.Builder
	var names []string
	for _, b := range optionalKnownBindings() {
		names = append(names, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(names, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`
class Packed$T{
 values:Array<$T>;
 constructor(head:$T,copy:$T=head,...values:Array<$T>){this.values=[head,copy,...values];}
}
class Spread$T{values:Array<$T>;constructor(...values:Array<$T>){this.values=values;}}
class Choice$T{
 values:Array<$T>;tag:uint64;
 constructor(values:Array<$T>){this.values=values;this.tag=uint64(100)+uint64(len(values));}
 constructor(...values:Array<$T>){this.values=values;this.tag=uint64(len(values));}
}
function Extend$T(this:$T,head:$T=this,...values:Array<$T>):Array<$T>{return [this,head,...values];}
function Run$T(x:uint64,y:uint64):void{
 const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b];
 const p=new Packed$T(a);for(const v of p.values){Trace$T(v);}
 const q=new Packed$T(b,a,...xs,b,...[]);for(const v of q.values){Trace$T(v);}
 const empty=new Spread$T();Traceuint64(uint64(len(empty.values)));
 const r=new Spread$T(a,...xs,b,...[]);for(const v of r.values){Trace$T(v);}
 type Local=Choice$T;const fixed=new Local(xs);const spread=new Choice$T(...xs);const zero=new Choice$T();
 Traceuint64(fixed.tag);Traceuint64(spread.tag);Traceuint64(zero.tag);
 for(const v of fixed.values){Trace$T(v);}for(const v of spread.values){Trace$T(v);}
 const e=a.Extend$T();for(const v of e){Trace$T(v);}
 const e2=b["Extend$T"](a,...xs,b);for(const v of e2){Trace$T(v);}
 const nested=():Array<$T>=>a.Extend$T(b,...xs);for(const v of nested()){Trace$T(v);}
 let changed=q;changed.values=arrayWrite(changed.values,0,a).value;
 Trace$T(arrayRead(q.values,0).value);Trace$T(arrayRead(changed.values,0).value);Trace$T(arrayRead(xs,0).value);
}`))
	}
	source.WriteString(`
function Choose(this:uint64,values:Array<uint64>):uint64{return this+uint64(100)+uint64(len(values));}
function Choose(this:uint64,...values:Array<uint64>):uint64{return this+uint64(len(values));}
function Extra(x:uint64,y:uint64):void{
 const xs:Array<uint64>=[x,y];Traceuint64(x.Choose(xs));Traceuint64(y.Choose(...xs));Traceuint64(x.Choose());
 const selected:(values:Array<uint64>)=>uint64=x.Choose;Traceuint64(selected(xs));
}
function result():int64{return 0;}`)
	return source.String()
}

func restConstructionObserved(a, b collectionValue) []collectionValue {
	var out []collectionValue
	trace := func(v ...collectionValue) { out = append(out, v...) }
	pack := func(head, copy collectionValue, values ...collectionValue) []collectionValue {
		return append([]collectionValue{head, copy}, values...)
	}
	spread := func(values ...collectionValue) []collectionValue { return append([]collectionValue{}, values...) }
	extend := func(receiver, head collectionValue, values ...collectionValue) []collectionValue {
		return append([]collectionValue{receiver, head}, values...)
	}
	xs := []collectionValue{a, b}
	trace(pack(a, a)...)
	q := pack(b, a, append(append([]collectionValue{}, xs...), b)...)
	trace(q...)
	trace(collectionToken(uint64(len(spread()))))
	trace(spread(append(append([]collectionValue{a}, xs...), b)...)...)
	fixed := append([]collectionValue{}, xs...)
	rest := spread(xs...)
	trace(collectionToken(uint64(100+len(fixed))), collectionToken(uint64(len(rest))), collectionToken(uint64(len(spread()))))
	trace(fixed...)
	trace(rest...)
	trace(extend(a, a)...)
	trace(extend(b, a, append(append([]collectionValue{}, xs...), b)...)...)
	nested := func() []collectionValue { return extend(a, b, xs...) }
	trace(nested()...)
	changed := append([]collectionValue{}, q...)
	changed[0] = a
	trace(q[0], changed[0], xs[0])
	return out
}
