package cppfrontendtest

import (
	"fmt"
	"strings"
)

const restMethodsHelpers = `
class StaticRest{
 static Emit<T extends comparable>(output:(v:T)=>void,head:T,...values:Array<T>):Array<T>{output(head);for(const v of values){output(v);}return [head,...values];}
 static Default<T=string>(xs:Array<T>=[],...more:Array<T>):Array<T>{return concat(xs,more);}
 static Pick(values:Array<uint64>):uint64{return uint64(len(values))+uint64(100);}
 static Pick(...values:Array<uint64>):uint64{return uint64(len(values));}
}
class Rest{
 base:uint64;
 Emit<T extends comparable>(output:(v:T)=>void,head:T,...values:Array<T>):Array<T>{Traceuint64(this.base);output(head);for(const v of values){output(v);}return [head,...values];}
 Merge<T extends comparable>(output:(v:T)=>void,head:T,copy:T=head,...values:Array<T>):Array<T>{Traceuint64(this.base);output(head);output(copy);for(const v of values){output(v);}return [head,copy,...values];}
 Empty<T=string>(...values:Array<T>):Array<T>{return values;}
 Read<Z extends integer=uint16>(n:uint64=this.base,...values:Array<uint64>):void{const width=sizeOf<Z>();Traceuint64(n);for(const v of values){Traceuint64(v);}}
 Pick(values:Array<uint64>):uint64{return uint64(len(values))+uint64(100);}
 Pick(...values:Array<uint64>):uint64{return uint64(len(values));}
}
`

func restMethodsSource() string {
	var source strings.Builder
	var imports []string
	for _, b := range optionalKnownBindings() {
		imports = append(imports, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(imports, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	source.WriteString(restMethodsHelpers)
	for _, f := range collectionFixtures() {
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(replace.Replace(`
function Observe$T(v:$T):void{Trace$T(v);}
function Run$T(x:uint64,y:uint64):void{
 type Local=StaticRest;const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b];const worker=new Rest(x);
 Local.Emit(Observe$T,a);Local.Emit<$T>(Observe$T,b,a,b);Local["Emit"]<$T>(Observe$T,a,...xs,b,...[]);
 worker.Emit(Observe$T,b,...xs);worker.Merge(Observe$T,a);worker["Merge"]<$T>(Observe$T,b,a,...xs,b);worker.Merge(Observe$T,a,b,...[],...xs);
 Traceuint64(uint64(len(Local.Default<$T>())));
 const joined=Local.Default<$T>(xs,a,...xs);for(const v of joined){Observe$T(v);}
 const empty=worker.Empty<$T>(a,...xs);for(const v of empty){Observe$T(v);}
 worker.Read();worker.Read<uint32>(y,...[x,y]);
 const words:Array<uint64>=[x,y];Traceuint64(worker.Pick(words));Traceuint64(worker.Pick(...words));Traceuint64(worker.Pick(x,y,x));
 Traceuint64(Local.Pick(words));Traceuint64(Local.Pick(...words));Traceuint64(Local.Pick());
 let changed=joined;changed=arrayWrite(changed,0,b).value;Observe$T(arrayRead(xs,0).value);Observe$T(arrayRead(joined,0).value);Observe$T(arrayRead(changed,0).value);
 Traceuint64(uint64(len(worker.Empty<$T>())));
 const nested=(v:$T=a):void=>{worker.Emit<$T>(Observe$T,v,...xs);};nested();
 const selected:(values:Array<uint64>)=>uint64=worker.Pick;Traceuint64(selected(words));
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return source.String()
}

func restMethodsObserved(a, b collectionValue, x, y uint64) []collectionValue {
	var observed []collectionValue
	trace := func(v ...collectionValue) { observed = append(observed, v...) }
	number := func(v uint64) { trace(collectionToken(v)) }
	emit := func(head collectionValue, values ...collectionValue) []collectionValue {
		trace(head)
		trace(values...)
		return append([]collectionValue{head}, values...)
	}
	xs := []collectionValue{a, b}
	emit(a)
	emit(b, a, b)
	emit(a, append(append([]collectionValue{}, xs...), b)...)
	member := func(head collectionValue, values ...collectionValue) []collectionValue {
		number(x)
		return emit(head, values...)
	}
	member(b, xs...)
	merge := func(head, copy collectionValue, values ...collectionValue) []collectionValue {
		number(x)
		trace(head, copy)
		trace(values...)
		return append([]collectionValue{head, copy}, values...)
	}
	merge(a, a)
	merge(b, a, append(append([]collectionValue{}, xs...), b)...)
	merge(a, b, xs...)
	combine := func(first, more []collectionValue) []collectionValue {
		return append(append([]collectionValue{}, first...), more...)
	}
	number(uint64(len(combine(nil, nil))))
	joined := combine(xs, append([]collectionValue{a}, xs...))
	trace(joined...)
	empty := func(values ...collectionValue) []collectionValue { return append([]collectionValue{}, values...) }
	trace(empty(append([]collectionValue{a}, xs...)...)...)
	read := func(n uint64, more ...uint64) {
		number(n)
		for _, v := range more {
			number(v)
		}
	}
	read(x)
	read(y, x, y)
	number(102)
	number(2)
	number(3)
	number(102)
	number(2)
	number(0)
	changed := append([]collectionValue(nil), joined...)
	changed[0] = b
	trace(xs[0], joined[0], changed[0])
	number(uint64(len(empty())))
	nested := func(v collectionValue) { member(v, xs...) }
	nested(a)
	selected := func(values []uint64) uint64 { return uint64(len(values)) + 100 }
	number(selected([]uint64{x, y}))
	return observed
}
