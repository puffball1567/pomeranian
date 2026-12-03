package cppfrontendtest

import "strings"

func ownerCallSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class SnapshotCell_$T {
 owner:Box<$T>;
 Read():$T{return boxRead(this.owner);}
 Put(v:$T):void{boxWrite(this.owner,v);}
 Flip(v:$T):$T{boxWrite(this.owner,v);return boxRead(this.owner);}
 Pair(a:$T,b:$T):[2]$T{boxWrite(this.owner,b);return [a,b];}
}
function Snapshot_$T(seed:uint64):[8]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new SnapshotCell_$T(box(left));
 p.Put(p.Read());const a=p.Read();p.Put(seed%uint64(2)==uint64(0)?p.Flip(right):p.Read());const b=p.Read();
 const pair=p.Pair(p.Read(),p.Flip(left));const c=p.Read();p.Put(p.Flip(right));const d=p.Read();
 return [a,b,pair[0],pair[1],c,d,left,right];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const ownerCallScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Put(n:int64):void{boxWrite(this.owner,n);this.writes++;}}
function Exercise(seed:int64):[4]int64{let p=new Counter(box(seed));for(let i=0;i<64;i++){p.Put(p.Read()+1);p.Put(p.Read()+1);p.Put(p.Read()-1);}const before=p.Read();p.Put(p.Read()+3);return [before,p.Read(),p.writes,boxRead(p.owner)];}function result():int64{return 0;}`

func ownerCallShapes() []string {
	return []string{
		ownedMethodCell + `function result():int64{let p=new Cell(box(0));const other=box(42);const view=boxRef(other);p.Put(refRead(view).value);return p.Read();}`,
		ownedMethodCell + `function result():int64{let p=new Cell(box(41));p.Put(p.Read()+1);return p.Read();}`,
		ownedMethodCell + `function Observe(p:Cell):int64{return p.Read()+2;}function result():int64{let p=new Cell(box(40));p.Put(Observe(p));return p.Read();}`,
		`class Cell{owner:Box<int64>;n:int64=20;Tick():int64{this.n=22;return this.n;}Combine(a:int64,b:int64):int64{boxWrite(this.owner,a+b);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Combine(p.n,p.Tick());}`,
		`class Cell{owner:Box<int64>;Tick():int64{boxWrite(this.owner,22);return 22;}Combine(a:int64,b:int64):int64{boxWrite(this.owner,a+b);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(20));return p.Combine(boxRead(p.owner),p.Tick());}`,
		`class Cell{owner:Box<int64>;n:int64=19;Step():int64{this.n++;return this.n;}Pair(a:int64,b:int64):int64{boxWrite(this.owner,a+b+1);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Pair(p.Step(),p.Step());}`,
		`class Cell{owner:Box<int64>;values:[2]int64=[20,21];Change():int64{this.values=[0,0];return 1;}Pair(a:[2]int64,n:int64):int64{boxWrite(this.owner,a[0]+a[1]+n);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Pair(p.values,p.Change());}`,
		`class Cell{owner:Box<int64>;data:{a:int64,b:int64}={a:20,b:21};Change():int64{this.data={a:0,b:0};return 1;}Pair(a:{a:int64,b:int64},n:int64):int64{boxWrite(this.owner,a.a+a.b+n);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Pair(p.data,p.Change());}`,
		`class Cell{owner:Box<int64>;text:string="abcdefghijklmnopqrstuvwxabcdefghijklmnopq";Change():int64{this.text="x";return 1;}Pair(s:string,n:int64):int64{boxWrite(this.owner,len(s)+n);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Pair(p.text,p.Change());}`,
		`class Cell{owner:Box<int64>;f:()=>int64=():int64=>20;Change():int64{this.f=():int64=>0;return 22;}Pair(f:()=>int64,n:int64):int64{boxWrite(this.owner,f()+n);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Pair(p.f,p.Change());}`,
		ownedMethodCell + `function Drop(p:Cell):int64{const next=p;return next.Read();}function result():int64{let p=new Cell(box(0));let other=new Cell(box(42));p.Put(Drop(other));return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Put(n:int64):void{boxWrite(this.owner,n);}Repeat(n:int64):void{if(n==0){return;}this.Put(this.Read()+1);this.Repeat(n-1);}}function result():int64{let p=new Cell(box(0));p.Repeat(42);return p.Read();}`,
		`class Cell{owner:Box<boolean>;Read():boolean{return boxRead(this.owner);}Flip():boolean{boxWrite(this.owner,true);return true;}Put(v:boolean):void{boxWrite(this.owner,v);}}function result():int64{let p=new Cell(box(false));p.Put(p.Read()||p.Flip());return p.Read()?42:0;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Add(v:int64):int64{boxWrite(this.owner,v+1);return boxRead(this.owner);}Put(v:int64):void{boxWrite(this.owner,v);}}function result():int64{let p=new Cell(box(41));p.Put(p.Add(p.Read()));return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Equal(v:int64):boolean{return v==boxRead(this.owner);}}function result():int64{const p=new Cell(box(42));return p.Equal(p.Read())?42:0;}`,
	}
}
func ownerCallBadSources() []string {
	return []string{
		ownedMethodCell + `function Drop(p:Cell):int64{const next=p;return next.Read();}function result():int64{let p=new Cell(box(0));let other=new Cell(box(42));p.Put(Drop(other));return other.Read();}`,
		ownedMethodCell + `function result():int64{let p=new Cell(box(42));const view=boxRef(p.owner);p.Put(refRead(view).value);return 0;}`,
		ownedMethodCell + `function result():int64{const p=new Cell(box(0));p.Put(p.Read()+1);return 0;}`,
		ownedMethodCell + `function Drop(p:Cell):int64{const next=p;return next.Read();}function result():int64{let p=new Cell(box(1));p.Put(Drop(p));return 0;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Step():int64{boxWrite(this.owner,1);return 1;}Put(v:int64):void{boxWrite(this.owner,v);}}function Hold(p:Cell,n:int64):int64{return p.Read()+n;}function result():int64{let p=new Cell(box(0));return Hold(p,p.Step()+p.Read());}`,
		`class Cell{owner:Box<int64>;Both(p:Cell):void{boxWrite(this.owner,boxRead(p.owner));}}function result():int64{let p=new Cell(box(0));p.Both(p);return 0;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Put(v:int64):void{boxWrite(this.owner,v);}get value():int64{this.Put(this.Read());return 0;}}function result():int64{return 0;}`,
	}
}
