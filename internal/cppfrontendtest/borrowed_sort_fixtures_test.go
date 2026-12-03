package cppfrontendtest

import (
	"fmt"
	"strings"
)

func borrowedSortSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		rows := []string{}
		ranks := []string{"int64(seed%uint64(5))", "2", "-1", "int64(seed%uint64(5))", "0"}
		for i, v := range f.items {
			rows = append(rows, fmt.Sprintf("{id:%d,rank:%s,value:%s}", i, ranks[i], v))
		}
		b.WriteString(strings.NewReplacer("$T", f.name, "$ROWS", strings.Join(rows, ","), "$ZERO", f.items[1]).Replace(`
type SortRow_$T={id:int64,rank:int64,value:$T};
class SortHost_$T{
 owner:Box<uint64>;mode:uint64;calls:uint64=0;
 Compare(a:SortRow_$T,b:SortRow_$T):int64{
  if(a.id==-1){return int64(this.calls);}if(a.id==-2){return int64(boxRead(this.owner));}
  const old=boxRead(this.owner);this.calls++;
  boxWrite(this.owner,old*uint64(1099511628211)+uint64(a.id+1)*uint64(17)+uint64(b.id+1));
  if(this.mode==0){return a.rank==b.rank?0:(a.rank<b.rank?-1:1);}
  if(this.mode==1){return 1;}if(this.mode==2){return -1;}
  return old%uint64(3)==0?0:(old%uint64(2)==0?-1:1);
 }
 Key(v:SortRow_$T,i:int64):int64{
  if(i==-1){return int64(this.calls);}if(i==-2){return int64(boxRead(this.owner));}
  const old=boxRead(this.owner);this.calls++;
  boxWrite(this.owner,old*uint64(1099511628211)+uint64(v.id+1)*uint64(17)+uint64(i+1));
  return (v.rank+int64(old%uint64(7))+i)%5;
 }
}
function Sorted_$T(seed:uint64):{values:[30]$T,ids:[20]uint64,stats:[8]uint64}{
 const xs:[5]SortRow_$T=[$ROWS];const dynamic:Array<SortRow_$T>=[...xs];
 const sentinel:SortRow_$T={id:-1,rank:0,value:$ZERO};const trace:SortRow_$T={id:-2,rank:0,value:$ZERO};
 let cmpHost=new SortHost_$T(box(seed),seed%uint64(4));
 const a=xs.toSorted(cmpHost.Compare);const ac=cmpHost.calls;const at=boxRead(cmpHost.owner);
 const compare=(new SortHost_$T(box(seed),seed%uint64(4))).Compare;const flip=seed%uint64(2);
 const wrapped=(a:SortRow_$T,b:SortRow_$T):int64=>flip==0?compare(a,b):compare(b,a);
 const b=dynamic.toSorted(wrapped);const bc=uint64(compare(sentinel,sentinel));const bt=uint64(compare(trace,trace));
 let keyHost=new SortHost_$T(box(seed),seed%uint64(4));const c=xs.toSortedBy(keyHost.Key);const cc=keyHost.calls;const ct=boxRead(keyHost.owner);
 const key=(new SortHost_$T(box(seed),seed%uint64(4))).Key;const offset=int64(seed%uint64(3));
 const by=(v:SortRow_$T,i:int64):int64=>key(v,i)+offset;
 const d=dynamic.toSortedBy(by);const dc=uint64(key(sentinel,-1));const dt=uint64(key(sentinel,-2));
 return {values:[a[0].value,a[1].value,a[2].value,a[3].value,a[4].value,
 arrayRead(b,0).value.value,arrayRead(b,1).value.value,arrayRead(b,2).value.value,arrayRead(b,3).value.value,arrayRead(b,4).value.value,
 c[0].value,c[1].value,c[2].value,c[3].value,c[4].value,
 arrayRead(d,0).value.value,arrayRead(d,1).value.value,arrayRead(d,2).value.value,arrayRead(d,3).value.value,arrayRead(d,4).value.value,
 xs[0].value,xs[1].value,xs[2].value,xs[3].value,xs[4].value,
 arrayRead(dynamic,0).value.value,arrayRead(dynamic,1).value.value,arrayRead(dynamic,2).value.value,arrayRead(dynamic,3).value.value,arrayRead(dynamic,4).value.value],
 ids:[uint64(a[0].id),uint64(a[1].id),uint64(a[2].id),uint64(a[3].id),uint64(a[4].id),
 uint64(arrayRead(b,0).value.id),uint64(arrayRead(b,1).value.id),uint64(arrayRead(b,2).value.id),uint64(arrayRead(b,3).value.id),uint64(arrayRead(b,4).value.id),
 uint64(c[0].id),uint64(c[1].id),uint64(c[2].id),uint64(c[3].id),uint64(c[4].id),
 uint64(arrayRead(d,0).value.id),uint64(arrayRead(d,1).value.id),uint64(arrayRead(d,2).value.id),uint64(arrayRead(d,3).value.id),uint64(arrayRead(d,4).value.id)],
 stats:[ac,at,bc,bt,cc,ct,dc,dt]};
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const borrowedSortScalarHost = `class SortCounter{
 owner:Box<int64>;calls:int64=0;
 Compare(a:int64,b:int64):int64{if(a==-99){return this.calls;}this.calls++;boxWrite(this.owner,a);return a==b?0:(a<b?-1:1);}
 Key(v:int64,i:int64):int64{if(i<0){return this.calls;}this.calls++;boxWrite(this.owner,v);return v+i;}
}`

func borrowedSortShapes() []string {
	p := borrowedSortScalarHost
	return []string{
		p + `function result():int64{const f=(new SortCounter(box(0))).Compare;const xs:[3]int64=[22,20,21];const ys=xs.toSorted(f);return ys[0]+ys[1]+1;}`,
		p + `function result():int64{const f=(new SortCounter(box(0))).Key;const xs:Array<int64>=[22,20,21];const ys=xs.toSortedBy(f);return arrayRead(ys,0).value+arrayRead(ys,1).value;}`,
		p + `function result():int64{let h=new SortCounter(box(0));const empty:[0]int64=[];const one:[1]int64=[42];empty.toSorted(h.Compare);const out=one.toSorted(h.Compare);return out[0]+h.calls;}`,
		p + `function result():int64{let h=new SortCounter(box(0));const empty:Array<int64>=[];const one:Array<int64>=[41];empty.toSortedBy(h.Key);const out=one.toSortedBy(h.Key);return arrayRead(out,0).value+h.calls;}`,
		p + `function result():int64{const a=(new SortCounter(box(0))).Compare;const b=(new SortCounter(box(0))).Compare;const salt=0;const cmp=(x:int64,y:int64):int64=>a(x,y)+b(x,y)+salt;const xs:[2]int64=[22,20];const ys=xs.toSorted(cmp);return ys[0]+ys[1];}`,
		`class H{owner:Box<int64>;Cmp<T extends ordered>(a:T,b:T):int8{boxWrite(this.owner,1);return a==b?int8(0):(a<b?int8(-128):int8(127));}}function result():int64{const cmp=(new H(box(0))).Cmp<int64>;const xs:Array<int64>=[22,20];const ys=xs.toSorted(cmp);return arrayRead(ys,0).value+arrayRead(ys,1).value;}`,
		p + `function result():int64{const method=(new SortCounter(box(0))).Compare;const cmp=(a:int64,b:int64):int64=>method(a,b);const xs:[2]int64=[22,20];const a=xs.toSorted(cmp);const b=a.map((v:int64):int64=>{const ys=xs.toSorted(cmp);return v+ys[0];});return b[0]+2;}`,
		`class H{owner:Box<int64>;Values():[2]int64{boxWrite(this.owner,42);return [22,20];}Compare(a:int64,b:int64):int64{return a==b?0:(a<b?-1:1);}}function result():int64{let h=new H(box(0));const out=h.Values().toSorted(h.Compare);return out[0]+out[1];}`,
		`class H{owner:Box<int64>;Key(v:int64,i:int64):int64{return v-i;}}function result():int64{const h=new H(box(0));const xs:[2]int64=[20,22];const out=xs.toSortedBy(h.Key);return out[0]+out[1];}`,
		`class H{owner:Box<int64>;Key<T extends integer>(v:int64,i:int64):T{boxWrite(this.owner,v);return T(v+i);}}function result():int64{const key=(new H(box(0))).Key<int16>;const xs:Array<int64>=[22,20];const out=xs.toSortedBy(key);return arrayRead(out,0).value+arrayRead(out,1).value;}`,
	}
}
