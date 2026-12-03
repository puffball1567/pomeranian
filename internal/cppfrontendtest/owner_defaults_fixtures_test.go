package cppfrontendtest

import "strings"

func ownerDefaultsSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class DefaultCell_$T {
 owner:Box<$T>;fallback:$T;
 Read():$T{return boxRead(this.owner);}
 Put(v:$T=this.Read()):void{boxWrite(this.owner,v);}
 Flip(v:$T):$T{boxWrite(this.owner,v);return boxRead(this.owner);}
 Mix(first:$T,second:$T=this.Flip(this.fallback),third:$T=first):[3]$T{boxWrite(this.owner,third);return [first,second,third];}
 Fresh(v:$T=this.Read()):Box<$T>{return box(v);}
 Peek(v:$T=this.Read()):$T{return v;}
}
function Defaults_$T(seed:uint64):[12]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new DefaultCell_$T(box(left),left);
 p.Put();const a=p.Read();p.Put(p.Flip(right));const b=p.Read();const first=p.Mix(p.Read());const after=p.Read();
 const second=p.Mix(p.Read(),p.Flip(left));const fresh=p.Fresh();const q=new DefaultCell_$T(box(left),right);
 return [a,b,first[0],first[1],first[2],after,second[0],second[1],second[2],boxRead(fresh),q.Peek(),p.Read()];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const ownerDefaultsScalarSource = `class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Update(base:int64,step:int64=1):void{boxWrite(this.owner,base+step);this.writes++;}}
function Exercise(seed:int64):[4]int64{let p=new Counter(box(seed));for(let i=0;i<64;i++){p.Update(p.Read());p.Update(p.Read());p.Update(p.Read(),-1);}const before=p.Read();p.Update(p.Read(),3);return [before,p.Read(),p.writes,boxRead(p.owner)];}function result():int64{return 0;}`

func ownerDefaultsShapes() []string {
	return []string{
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(n:int64,other:int64=this.Read()):void{boxWrite(this.owner,n+other);}}function result():int64{let p=new Cell(box(21));p.Set(p.Read());return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(n:int64=this.Read()+1):void{boxWrite(this.owner,n);}}function result():int64{let p=new Cell(box(41));p.Set();return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(a:int64=this.Read(),b:int64=a+1,c:int64=1):void{boxWrite(this.owner,a+b+c);}}function result():int64{let p=new Cell(box(20));p.Set();return p.Read();}`,
		`class Cell{owner:Box<int64>;n:int64=20;Next():int64{this.n=22;return this.n;}Set(a:int64,b:int64=this.Next()):void{boxWrite(this.owner,a+b);}}function result():int64{let p=new Cell(box(0));p.Set(p.n);return boxRead(p.owner);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Peek(n:int64=this.Read()):int64{return n;}}function result():int64{const p=new Cell(box(42));return p.Peek();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Peek(n:int64=this.Read()):int64{return n;}get value():int64{return this.Peek();}}function result():int64{const p=new Cell(box(42));return p.value;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Put(n:int64,step:int64=this.Read()):void{boxWrite(this.owner,n+step);}set value(v:int64){this.Put(v);}}function result():int64{let p=new Cell(box(20));p.value=22;return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(n:int64,other:Box<int64> = box(this.Read())):void{boxWrite(this.owner,n+boxRead(other));}}function result():int64{let p=new Cell(box(21));p.Set(p.Read());return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Reset(next:Box<int64> = box(this.Read()+1)):void{this.owner=next;}}function result():int64{let p=new Cell(box(41));p.Reset();return p.Read();}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Make(n:int64=this.Read()):Box<int64>{return box(n);}}function result():int64{const p=new Cell(box(42));const v=p.Make();return boxRead(v);}`,
		`class Cell{owner:Box<int64>;values:[2]int64=[20,21];Change():int64{this.values=[0,0];return 1;}Set(v:[2]int64,n:int64=this.Change()):int64{boxWrite(this.owner,v[0]+v[1]+n);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Set(p.values);}`,
		`class Cell{owner:Box<int64>;text:string="abcdefghijklmnopqrstuvwxabcdefghijklmnopq";Change():int64{this.text="x";return 1;}Set(v:string,n:int64=this.Change()):int64{boxWrite(this.owner,len(v)+n);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Set(p.text);}`,
		`class Cell{owner:Box<int64>;f:()=>int64=():int64=>20;Change():int64{this.f=():int64=>0;return 22;}Set(f:()=>int64,n:int64=this.Change()):int64{boxWrite(this.owner,f()+n);return boxRead(this.owner);}}function result():int64{let p=new Cell(box(0));return p.Set(p.f);}`,
		`class Cell{owner:Box<int64>;calls:int64=0;Next():int64{this.calls++;return 99;}Set(n:int64,step:int64=this.Next()):void{boxWrite(this.owner,n+step);}}function result():int64{let p=new Cell(box(0));p.Set(42,0);return boxRead(p.owner)-p.calls;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(n:int64=this.Read()+1):void{boxWrite(this.owner,n);}}type Alias=Cell;function result():int64{let p:Alias=new Alias(box(41));p.Set();return p.Read();}`,
		`function Add(n:int64):int64{return n+1;}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(n:int64=Add(this.Read())):void{boxWrite(this.owner,n);}}function result():int64{let p=new Cell(box(41));p.Set();return p.Read();}`,
		ownedMethodCell + `function Take(p:Cell,n:int64=0):int64{const next=p;return next.Read()+n;}function result():int64{let p=new Cell(box(42));return Take(p);}`,
		ownedMethodCell + `class Sink{static Take(p:Cell,n:int64=0):int64{const next=p;return next.Read()+n;}}function result():int64{let p=new Cell(box(42));return Sink.Take(p);}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Put(n:int64,step:int64=1):void{boxWrite(this.owner,n+step);}Forward(n:int64=this.Read()):void{this.Put(n);}}function result():int64{let p=new Cell(box(41));p.Forward();return p.Read();}`,
		`class Cell{owner:Box<int64>;trace:int64=0;Observe():int64{this.trace=this.trace*10+1;return boxRead(this.owner);}Default():int64{this.trace=this.trace*10+2;return 2;}Set(n:int64,step:int64=this.Default()):void{this.trace=this.trace*10+3;boxWrite(this.owner,n+step);}}function result():int64{let p=new Cell(box(40));p.Set(p.Observe());return p.trace==123?boxRead(p.owner):0;}`,
	}
}

func ownerDefaultsBadSources() []string {
	return []string{
		`class Cell{owner:Box<int64>;Set(n:int64=1):void{boxWrite(this.owner,n);}}function result():int64{const p=new Cell(box(0));p.Set();return 0;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Set(n:int64,step:int64=1):void{boxWrite(this.owner,n+step);}}function result():int64{const p=new Cell(box(0));p.Set(p.Read());return 0;}`,
		`class Cell{owner:Box<int64>;Set(n:int64,step:int64=1):void{boxWrite(this.owner,n+step);}}function Drop(p:Cell):int64{const moved=p;return 1;}function result():int64{let p=new Cell(box(0));p.Set(Drop(p));return 0;}`,
		`class Cell{owner:Box<int64>;Set(n:int64=Drop(this)):void{boxWrite(this.owner,n);}}function Drop(p:Cell):int64{const moved=p;return 1;}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Step():int64{boxWrite(this.owner,42);return 42;}Peek(n:int64=this.Step()):int64{return n;}get value():int64{return this.Peek();}}function result():int64{return 0;}`,
		`class Cell{owner:Box<int64>;Step():int64{boxWrite(this.owner,42);return 42;}Peek(n:int64=this.Step()):int64{return n;}}function result():int64{const p=new Cell(box(0));return p.Peek();}`,
		`class Cell{owner:Box<int64>;Set(n:int64=1):void{boxWrite(this.owner,n);}}function result():int64{let p=new Cell(box(0));const view=boxRef(p.owner);p.Set();return refRead(view).value;}`,
		`class Cell{owner:Box<int64>;Set(n:int64=1):void{boxWrite(this.owner,n);}}function result():int64{let p=new Cell(box(0));let next=p;p.Set();return boxRead(next.owner);}`,
		ownedMethodCell + `function Take(p:Cell,n:int64=0):int64{const next=p;return next.Read()+n;}function result():int64{let p=new Cell(box(1));Take(p);return p.Read();}`,
	}
}
