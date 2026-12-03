package cppfrontendtest

const borrowedArrayCounter = `class Counter{
 owner:Box<int64>;
 Before(n:int64):int64{const old=boxRead(this.owner);boxWrite(this.owner,n);return old;}
 Read(n:int64):int64{return boxRead(this.owner)+n;}
}`

func borrowedArrayPrograms() []string {
	p := borrowedArrayCounter
	return []string{
		p + `function result():int64{const before=(new Counter(box(40))).Before;const xs:[2]int64=[1,2];const ys=xs.map(before);return ys[0]+ys[1]+1;}`,
		p + `function result():int64{const before=(new Counter(box(40))).Before;const xs:Array<int64>=[1,2];const ys=xs.map((v:int64):int64=>before(v));return arrayRead(ys,0).value+arrayRead(ys,1).value+1;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:[3]int64=[10,20,30];const shift=2;const f=(v:int64,i:int64):int64=>before(v)+shift+i;const ys=xs.map(f);return ys[2]+ys[1]+5;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:Array<int64>=[1,2,3];const pred=(v:int64):boolean=>before(v)>=0;const ys=xs.filter(pred);return len(ys)+before(39)+36;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:[3]int64=[1,2,3];const fold=(a:int64,v:int64,i:int64):int64=>a+before(v)+i;return xs.reduce(fold,before(30))+6;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:Array<int64>=[1,2,3];const fold=(a:int64,v:int64):int64=>a+before(v);return xs.reduceRight(fold,before(7))+30;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:[2]int64=[40,41];const visit=(v:int64):void=>{before(v);};xs.forEach(visit);return before(0)+1;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:Array<int64>=[40,41];const pred=(v:int64):boolean=>before(v)==40;return xs.findOr(pred,before(3))+1;}`,
		p + `function result():int64{const before=(new Counter(box(0))).Before;const xs:Array<int64>=[1,2];const ys=xs.flatMap((v:int64):[2]int64=>[before(v),v]);return len(ys)+before(0)+36;}`,
		p + `function result():int64{const a=(new Counter(box(10))).Before;const b=(new Counter(box(20))).Before;const xs:[2]int64=[1,2];const pair=(v:int64):int64=>a(v)+b(v);const ys=xs.map(pair);return ys[0]+ys[1]+10;}`,
		p + `function result():int64{let owner=new Counter(box(40));const xs:[2]int64=[1,2];const ys=xs.map(owner.Before);return ys[0]+ys[1]+1;}`,
		p + `function result():int64{const owner=new Counter(box(40));const xs:Array<int64>=[1,2];const ys=xs.map(owner.Read);return arrayRead(ys,0).value+1;}`,
		`class Cell{owner:Box<int64>;Echo<T>(v:T):T{boxWrite(this.owner,42);return v;}}function result():int64{const method=(new Cell(box(0))).Echo<int64>;const xs:[2]int64=[20,22];const ys=xs.map(method);return ys[0]+ys[1];}`,
		`class Cell{owner:Box<uint8>;Fold(a:uint8,v:uint8):uint8{boxWrite(this.owner,v);return a+v;}}function result():int64{const method=(new Cell(box(uint8(0)))).Fold;const xs:[2]uint8=[20,22];return int64(xs.reduce(method,0));}`,
		p + `function result():int64{const before=(new Counter(box(40))).Before;const inner:[2]int64=[1,2];const outer:[1]int64=[0];const ys=outer.map((v:int64):int64=>{const rows=inner.map(before);return rows[0]+v;});return ys[0]+2;}`,
		`class Cell{items:Array<Box<int64>>;Write(n:int64):int64{const old=arrayBoxRead(this.items,0).value;arrayBoxWrite(this.items,0,n);return old;}}function result():int64{const write=(new Cell([box(0)])).Write;const xs:[2]int64=[1,2];const ys=xs.map(write);return ys[1]+41;}`,
	}
}
