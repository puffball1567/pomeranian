package cppfrontendtest

import (
	"fmt"
	"strings"
)

const staticGenericHelpers = `
class Ops{
 static readonly rank:int64=7
 static Pair<T>(head:T,tail:T=head):Array<T>{return [head,tail];}
 static Empty<T=string>(xs:Array<T>=[]):Array<T>{return xs;}
 static Visit<T extends comparable>(output:(v:T)=>void,head:T,tail:T=head):Array<T>{output(head);output(tail);return [head,tail];}
 static Phantom<Z extends integer=int16,T extends comparable=string>(output:(v:T)=>void,head:T,tail:T=head):void{const width=sizeOf<Z>();output(head);output(tail);}
 static Wrap<Z extends integer,T extends comparable>(out:(v:T)=>void,a:T,b:T):void{
  type Local=Ops;const output=out;const head=a;const other=b;
  const action=(v:T=head):void=>{Local.Visit<T>?.(output,v);};action?.();const alias=action;alias?.(other);
  ((v:T=other):void=>{Ops.Visit?.(output,v,head);})?.();
 }
 static Recur<T>(v:T,n:int64=2):T{if(n<=0){return v;}return Ops.Recur<T>(v,n-1);}
}
`

func staticGenericSource() string {
	var source strings.Builder
	var imports []string
	for _, binding := range optionalKnownBindings() {
		imports = append(imports, binding.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(imports, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	source.WriteString(staticGenericHelpers)
	for _, f := range collectionFixtures() {
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(replace.Replace(`
function Observe$T(v:$T):void{Trace$T(v);}
function Run$T(x:uint64,y:uint64):void{
 type Local=Ops;const a:$T=$A;const b:$T=$B;
 const pair=Local.Pair(a);Observe$T(arrayRead(pair,0).value);Observe$T(arrayRead(pair,1).value);
 const explicit=Local["Pair"]<$T>(b,a);Observe$T(arrayRead(explicit,0).value);Observe$T(arrayRead(explicit,1).value);
 let changed=pair;changed=arrayWrite(changed,0,b).value;Observe$T(arrayRead(pair,0).value);Observe$T(arrayRead(changed,0).value);
 Local.Visit?.(Observe$T,a);Local["Visit"]<$T>?.(Observe$T,b,a);
 const selected:(output:(v:$T)=>void,a:$T,b:$T)=>Array<$T>=Local.Visit;
 selected?.(Observe$T,b);const alias=selected;alias?.(Observe$T,a,b);
 const specialized=Local.Visit<$T>;specialized?.(Observe$T,b);
 const computed=Local["Pair"]<$T>;const copied=computed(b);Observe$T(arrayRead(copied,0).value);Observe$T(arrayRead(copied,1).value);
 Ops.Wrap<int16,$T>(Observe$T,a,b);
 const phantom=Local.Phantom<uint32,$T>;phantom?.(Observe$T,b);
 Local.Empty<$T>?.();Local.Empty?.();Observe$T(Local.Recur<$T>(b));
 {const Local=0;alias?.(Observe$T,a);}
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return source.String()
}

func staticGenericObserved(a, b collectionValue) []collectionValue {
	var observed []collectionValue
	trace := func(v ...collectionValue) { observed = append(observed, v...) }
	pair := func(head, tail collectionValue) []collectionValue { return []collectionValue{head, tail} }
	original := pair(a, a)
	trace(original...)
	trace(pair(b, a)...)
	changed := append([]collectionValue(nil), original...)
	changed[0] = b
	trace(original[0], changed[0])
	visit := func(head, tail collectionValue) []collectionValue { trace(head, tail); return pair(head, tail) }
	visit(a, a)
	visit(b, a)
	selected := visit
	selected(b, b)
	alias := selected
	alias(a, b)
	specialized := visit
	specialized(b, b)
	computed := pair
	trace(computed(b, b)...)
	wrap := func(head, other collectionValue) {
		action := func(v collectionValue) { visit(v, v) }
		action(head)
		alias := action
		alias(other)
		immediate := func(v collectionValue) { visit(v, head) }
		immediate(other)
	}
	wrap(a, b)
	phantom := visit
	phantom(b, b)
	var recur func(collectionValue, int) collectionValue
	recur = func(v collectionValue, n int) collectionValue {
		if n <= 0 {
			return v
		}
		return recur(v, n-1)
	}
	trace(recur(b, 2))
	alias(a, a)
	return observed
}
