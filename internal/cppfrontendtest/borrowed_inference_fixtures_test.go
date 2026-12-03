package cppfrontendtest

import "strings"

const borrowedInferenceHost = `class InferenceHost{
 owner:Box<int64>;calls:int64=0;
 Mark():void{this.calls++;boxWrite(this.owner,boxRead(this.owner)+1);}
 Identity<T>(v:T):T{this.Mark();return v;}
 Prefix<P,T>(v:T):T{this.Mark();return v;}
 Default<T=uint8>(v:T):T{this.Mark();return v;}
 Indexed<T,I extends integer>(v:T,i:I):T{this.Mark();return v;}
 Odd<T>(v:T,i:int64):boolean{this.Mark();return i%2!=0;}
 Pair<T>(v:T):[2]T{this.Mark();return [v,v];}
 Many<T>(v:T):Array<T>{this.Mark();return [v,v];}
 Compare<T>(a:T,b:T):int64{this.Mark();return 0;}
 ReverseKey<T>(v:T,i:int64):int64{this.Mark();return -i;}
 Last<T>(a:T,v:T):T{this.Mark();return v;}
 Count<T>(a:int64,v:T):int64{this.Mark();return a+1;}
 Seed<A,T>(a:A,v:T):A{this.Mark();return a;}
 Touch<T>(v:T):void{this.Mark();}
}`

func borrowedInferenceSource() string {
	var b strings.Builder
	b.WriteString(borrowedInferenceHost)
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ","), "$FALLBACK", f.items[4]).Replace(`
function Inferred_$T(seed:uint64,n:uint32):{arrays:[9]Array<$T>,values:[6]$T,metrics:[10]int64,state:[2]int64}{
 const all:Array<$T>=[$ITEMS];const xs=slice(all,0,int64(n));const fallback:$T=$FALLBACK;
 let h=new InferenceHost(box(0));xs.forEach(h.Touch);
 const a=xs.map(h.Identity);const b=xs.map(h.Prefix<int8>);const c=xs.map(h.Default);const d=xs.map(h.Indexed);
 const e=xs.filter(h.Odd);const f=xs.flatMap(h.Pair);const g=xs.flatMap(h.Many);const j=xs.toSorted(h.Compare);const k=xs.toSortedBy(h.ReverseKey);
 const last=xs.reduce(h.Last,fallback);const first=xs.reduceRight(h.Last,fallback);const found=xs.findOr(h.Odd,fallback);const foundLast=xs.findLastOr(h.Odd,fallback);const checked=xs.find(h.Odd);const checkedLast=xs.findLast(h.Odd);
 const every=xs.every(h.Odd)?1:0;const some=xs.some(h.Odd)?1:0;const index=xs.findIndex(h.Odd);const lastIndex=xs.findLastIndex(h.Odd);const count=xs.countIf(h.Odd);
 const total=xs.reduce(h.Count,0);const right=xs.reduceRight(h.Count,0);const seeded=xs.reduce(h.Seed,uint8(255));
 return {arrays:[a,b,c,d,e,f,g,j,k],values:[last,first,found,foundLast,checked.value,checkedLast.value],metrics:[every,some,index,lastIndex,count,total,right,int64(seeded),checked.ok?1:0,checkedLast.ok?1:0],state:[h.calls,boxRead(h.owner)]};
}
function FixedInferred_$T(seed:uint64):{arrays:[3][3]$T,values:[2]$T,metrics:[3]int64,state:[2]int64}{
 const full:[5]$T=[$ITEMS];const xs:[3]$T=[full[0],full[1],full[2]];const fallback:$T=$FALLBACK;let h=new InferenceHost(box(0));xs.forEach(h.Touch);
 const a=xs.map(h.Identity);const b=xs.map(h.Default);const c=xs.toSortedBy(h.ReverseKey);const first=xs.reduce(h.Last,fallback);const last=xs.reduceRight(h.Last,fallback);
 const count=xs.countIf(h.Odd);const left=xs.reduce(h.Count,0);const right=xs.reduceRight(h.Count,0);
 return {arrays:[a,b,c],values:[first,last],metrics:[count,left,right],state:[h.calls,boxRead(h.owner)]};
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}
func borrowedInferenceShapes() []string {
	p := borrowedInferenceHost
	return []string{
		p + `function result():int64{let h=new InferenceHost(box(0));const xs:[2]uint8=[20,22];const out=xs.map(h.Default);return int64(out[0])+int64(out[1]);}`,
		p + `function result():int64{let h=new InferenceHost(box(0));const xs:[2]uint8=[20,22];return int64(xs.reduce(h.Last,0))+20;}`,
		`class H{owner:Box<int64>;Fold<A,T>(a:A,v:T):A{return a;}}function result():int64{const h=new H(box(0));const xs:Array<string>=["a","b"];return int64(xs.reduce(h.Fold,uint8(42)));}`,
		`class H{owner:Box<int64>;Copy<T,U=T>(v:T):T{return v;}}function result():int64{const h=new H(box(0));const xs:Array<int64>=[20,22];const out=xs.map(h.Copy);return arrayRead(out,0).value+arrayRead(out,1).value;}`,
		`class H{owner:Box<int64>;Copy<P,T=P>(v:T):T{return v;}}function result():int64{const h=new H(box(0));const xs:[2]int8=[20,22];const out=xs.map(h.Copy<int8>);return int64(out[0])+int64(out[1]);}`,
		`class H{owner:Box<int64>;Seed():uint8{boxWrite(this.owner,1);return uint8(42);}Fold<A,T>(a:A,v:T):A{boxWrite(this.owner,boxRead(this.owner)+1);return a;}}function result():int64{let h=new H(box(0));const xs:Array<string>=["x","y"];const value=xs.reduce(h.Fold,h.Seed());return int64(value)+boxRead(h.owner)-3;}`,
		p + `function result():int64{let h=new InferenceHost(box(0));const xs:[2]int64=[20,22];const out=xs.map(h.Identity<int64>);return out[0]+out[1];}`,
		`class H{owner:Box<int64>;Copy<T extends comparable>(v:T):T{return v;}}function result():int64{const h=new H(box(0));const xs:[2]{n:int64}=[{n:20},{n:22}];const out=xs.map(h.Copy);return out[0].n+out[1].n;}`,
		`class H{owner:Box<int64>;Key<T extends integer=uint8>(v:int64):T{return T(v);}}function result():int64{const h=new H(box(0));const xs:[2]int64=[22,20];const out=xs.toSortedBy(h.Key);return out[0]+out[1];}`,
	}
}
