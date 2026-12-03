package cppfrontendtest

import (
	"fmt"
	"strings"
)

const instanceGenericHelpers = `
class Receiver{
 base:uint64;items:Array<uint64>;table:Map<string,uint64>;
 Visit<T extends comparable>(output:(v:T)=>void,head:T,tail:T=head):Array<T>{
  Traceuint64(this.base);Traceuint64(arrayRead(this.items,0).value);Traceuint64(mapGet(this.table,"leaf").value);output(head);output(tail);return [head,tail];
 }
 Read<Z extends integer=uint16>(v:uint64=this.base):Array<uint64>{
  Traceuint64(this.base);Traceuint64(arrayRead(this.items,0).value);Traceuint64(mapGet(this.table,"leaf").value);Traceuint64(uint64(sizeOf<Z>()));Traceuint64(v);return [v];
 }
 Recur<T>(v:T,n:int64=2):T{if(n<=0){return v;}return this.Recur<T>(v,n-1);}
}
function Relay<Unused extends integer,T extends comparable>(receiver:Receiver,emit:(v:T)=>void,value:T):void{
 const output=emit;const saved=value;const method=receiver.Visit<T>;
 const nested=(v:T=saved):void=>{method?.(output,v);};nested?.();
}
`

func instanceGenericSource() string {
	var source strings.Builder
	var imports []string
	for _, binding := range optionalKnownBindings() {
		imports = append(imports, binding.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";`, strings.Join(imports, ","))
	source.WriteString(`function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`)
	source.WriteString(instanceGenericHelpers)
	for _, f := range collectionFixtures() {
		replace := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(replace.Replace(`
function Observe$T(v:$T):void{Trace$T(v);}
function Run$T(x:uint64,y:uint64):void{
 const a:$T=$A;const b:$T=$B;
 let receiver=new Receiver(x,[x,y],mapSet(new Map<string,uint64>(),"leaf",x));
 receiver.Visit(Observe$T,a);receiver["Visit"]<$T>(Observe$T,b,a);
 const method=receiver.Visit<$T>;
 receiver.base=y;receiver.items=arrayWrite(receiver.items,0,y).value;receiver.table=mapSet(receiver.table,"leaf",y);
 method(Observe$T,b);const alias=method;alias?.(Observe$T,a,b);
 const typed:(output:(v:$T)=>void,a:$T,b:$T)=>Array<$T>=receiver.Visit;typed?.(Observe$T,b);
 Relay<int16,$T>(receiver,Observe$T,a);receiver.Visit<$T>(Observe$T,b);
 const read=receiver.Read;const read32=receiver["Read"]<uint32>;
 receiver.base=x;receiver.items=arrayWrite(receiver.items,0,x).value;receiver.table=mapSet(receiver.table,"leaf",x);
 read?.();read32?.();Traceuint64(receiver.base);Traceuint64(arrayRead(receiver.items,0).value);Traceuint64(mapGet(receiver.table,"leaf").value);
 Observe$T(receiver.Recur<$T>(b));
}`))
	}
	source.WriteString(`function result():int64{return 0;}`)
	return source.String()
}

func instanceGenericObserved(a, b collectionValue, x, y uint64) []collectionValue {
	type receiver struct {
		base  uint64
		items []uint64
		table map[string]uint64
	}
	clone := func(r receiver) receiver {
		return receiver{r.base, append([]uint64(nil), r.items...), map[string]uint64{"leaf": r.table["leaf"]}}
	}
	var observed []collectionValue
	prefix := func(r receiver) {
		observed = append(observed, collectionToken(r.base), collectionToken(r.items[0]), collectionToken(r.table["leaf"]))
	}
	visit := func(r receiver, head, tail collectionValue) []collectionValue {
		prefix(r)
		observed = append(observed, head, tail)
		return []collectionValue{head, tail}
	}
	r := receiver{x, []uint64{x, y}, map[string]uint64{"leaf": x}}
	visit(r, a, a)
	visit(r, b, a)
	snapshot := clone(r)
	method := func(head, tail collectionValue) { visit(snapshot, head, tail) }
	r.base, r.items[0], r.table["leaf"] = y, y, y
	method(b, b)
	alias := method
	alias(a, b)
	typedSnapshot := clone(r)
	typed := func(head, tail collectionValue) { visit(typedSnapshot, head, tail) }
	typed(b, b)
	relay := func(r receiver, value collectionValue) {
		saved := clone(r)
		method := func(v collectionValue) { visit(saved, v, v) }
		nested := func(v collectionValue) { method(v) }
		nested(value)
	}
	relay(r, a)
	visit(r, b, b)
	readSnapshot, read32Snapshot := clone(r), clone(r)
	read := func(r receiver, width uint64) {
		prefix(r)
		observed = append(observed, collectionToken(width), collectionToken(r.base))
	}
	r.base, r.items[0], r.table["leaf"] = x, x, x
	read(readSnapshot, 2)
	read(read32Snapshot, 4)
	prefix(r)
	var recur func(collectionValue, int) collectionValue
	recur = func(v collectionValue, n int) collectionValue {
		if n <= 0 {
			return v
		}
		return recur(v, n-1)
	}
	observed = append(observed, recur(b, 2))
	return observed
}
