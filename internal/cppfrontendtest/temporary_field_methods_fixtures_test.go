package cppfrontendtest

import "strings"

func temporaryFieldMethodsSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
 type TemporaryResource_$T={owner:Box<$T>,spare:Box<$T>};
 type TemporaryArray_$T={items:Array<Box<$T>>,spare:Box<$T>};
 function Resource_$T(a:$T,b:$T):TemporaryResource_$T{return {owner:box(a),spare:box(b)};}
 function ResourceArray_$T(a:$T,b:$T):TemporaryArray_$T{return {items:[box(a)],spare:box(b)};}
 class TemporaryCell_$T{
 owner:Box<$T>;
 Read():$T{return boxRead(this.owner);}
 Borrow(v:Box<$T>,before:$T):[2]$T{return [boxRead(v),before];}
 Mutate(v:Box<$T>,next:$T,before:$T):[2]$T{boxWrite(v,next);boxWrite(this.owner,boxRead(v));return [boxRead(v),before];}
 Adopt(v:Box<$T>,before:$T):$T{this.owner=v;return before;}
 Copy(v:Box<$T>,before:$T=this.Read()):$T{boxWrite(this.owner,boxRead(v));return before;}
 Generic<V>(v:Box<$T>,next:$T,tag:V):V{boxWrite(v,next);return tag;}
 Clone(v:Box<$T>,before:$T):Box<$T>{return box(boxRead(v));}
 Values(v:Array<Box<$T>>,before:$T):$T{return arrayBoxRead(v,0).value;}
 Change(v:Array<Box<$T>>,next:$T,before:$T):$T{arrayBoxWrite(v,0,next);return arrayBoxRead(v,0).value;}
 Take(v:Array<Box<$T>>,before:$T):Array<Box<$T>>{return v;}
 }
 function TemporaryField_$T(seed:uint64):[18]$T{
 const left:$T=$LEFT;const right:$T=$RIGHT;let p=new TemporaryCell_$T(box(left));
 const borrowed=p.Borrow(Resource_$T(right,left).owner,p.Read());
 const changed=p.Mutate(Resource_$T(right,left).owner,right,p.Read());const afterChange=p.Read();
 const adopted=p.Adopt(Resource_$T(left,right).owner,p.Read());const afterAdopt=p.Read();
 const copied=p.Copy(Resource_$T(right,left).owner);const afterCopy=p.Read();
 const generic=p.Generic<$T>(Resource_$T(left,right).owner,left,p.Read());
 const cloned=p.Clone(Resource_$T(left,right).owner,p.Read());
 const fresh=(new TemporaryCell_$T(box(left))).Borrow(Resource_$T(right,left).owner,left);
 const selected=p.Adopt((seed%2==0?Resource_$T(left,right):Resource_$T(right,left)).owner,p.Read());const afterSelect=p.Read();
 const arrayRead=p.Values(ResourceArray_$T(left,right).items,p.Read());
 const arrayMut=p.Change(ResourceArray_$T(right,left).items,left,p.Read());
 const arrayOwned=p.Take(ResourceArray_$T(right,left).items,p.Read());
 return [borrowed[0],borrowed[1],changed[0],changed[1],afterChange,adopted,afterAdopt,copied,afterCopy,generic,boxRead(cloned),fresh[0],fresh[1],selected,afterSelect,arrayRead,arrayMut,arrayBoxRead(arrayOwned,0).value];
 }
 `))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

const temporaryFieldPrelude = `type Resource={owner:Box<int64>,spare:Box<int64>};function ResourceOf(n:int64):Resource{return {owner:box(n),spare:box(99)};}function Forward(r:Resource):Resource{return r;}
class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Borrow(v:Box<int64>,n:int64):int64{return boxRead(v)+n;}Mutate(v:Box<int64>,n:int64):int64{boxWrite(v,n);boxWrite(this.owner,boxRead(v));return this.Read();}Adopt(v:Box<int64>,n:int64):int64{this.owner=v;return this.Read()+n;}Clone(v:Box<int64>,n:int64):Box<int64>{return box(boxRead(v)+n);}}
function Make(n:int64):Cell{return new Cell(box(n));}`

func temporaryFieldMethodsShapes() []string {
	return []string{
		temporaryFieldPrelude + `function Build(p:Cell):Resource{p.Mutate(box(0),22);return ResourceOf(20);}function result():int64{let p=Make(0);return p.Borrow(Build(p).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(0);return p.Adopt(ResourceOf(20).owner,p.Mutate(box(0),22));}`,
		`type Resource={owner:Box<int64>,spare:Box<int64>};function Fresh(n:int64):Resource{return {owner:box(n),spare:box(99)};}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Pair(a:Box<int64>,b:Box<int64>,n:int64):int64{boxWrite(a,boxRead(b));this.owner=a;return this.Read()+n;}}function result():int64{let p=new Cell(box(20));return p.Pair(Fresh(0).owner,Fresh(22).owner,p.Read());}`,
		`type Resource={owner:Box<int64>,spare:Box<int64>};function Fresh(n:int64):Resource{return {owner:box(n),spare:box(99)};}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Pair(a:Box<int64>,b:Box<int64>,n:int64):int64{boxWrite(a,boxRead(b));this.owner=a;return this.Read()+n;}}function result():int64{let p=new Cell(box(20));const source=Fresh(22);return p.Pair(Fresh(0).owner,source.owner,p.Read());}`,

		temporaryFieldPrelude + `function result():int64{const p=Make(20);return p.Borrow(ResourceOf(22).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(40);return p.Mutate(ResourceOf(0).owner,p.Read()+2);}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);return p.Adopt(ResourceOf(22).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{return Make(20).Borrow(ResourceOf(22).owner,20);}`,
		temporaryFieldPrelude + `function result():int64{return Make(0).Mutate(ResourceOf(0).owner,42);}`,
		temporaryFieldPrelude + `function result():int64{return Make(0).Adopt(ResourceOf(22).owner,20);}`,
		temporaryFieldPrelude + `function result():int64{const p=Make(20);return p.Borrow((true?ResourceOf(22):ResourceOf(1)).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);const r=ResourceOf(22);return p.Adopt((true?r:ResourceOf(0)).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);const r=ResourceOf(22);return p.Adopt(Forward(r).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{const p=Make(20);const r=ResourceOf(22);return p.Borrow({...r}.owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);return p.Adopt((new Cell(box(22))).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{const p=Make(20);const owned=p.Clone(ResourceOf(22).owner,p.Read());return boxRead(owned);}`,
		`type Resource={items:Array<Box<int64>>,spare:Box<int64>};function Fresh():Resource{return {items:[box(22)],spare:box(99)};}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}ReadArray(v:Array<Box<int64>>,n:int64):int64{return arrayBoxRead(v,0).value+n;}}function result():int64{const p=new Cell(box(20));return p.ReadArray(Fresh().items,p.Read());}`,
		`type Resource={items:Array<Box<int64>>,spare:Box<int64>};function Fresh():Resource{return {items:[box(0)],spare:box(99)};}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Change(v:Array<Box<int64>>,n:int64):int64{arrayBoxWrite(v,0,n);return arrayBoxRead(v,0).value;}}function result():int64{const p=new Cell(box(40));return p.Change(Fresh().items,p.Read()+2);}`,
		`type Resource={items:Array<Box<int64>>,spare:Box<int64>};function Fresh():Resource{return {items:[box(42)],spare:box(99)};}class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Take(v:Array<Box<int64>>,n:int64):Array<Box<int64>>{return v;}}function result():int64{const p=new Cell(box(0));const held=p.Take(Fresh().items,p.Read());return arrayBoxRead(held,0).value;}`,
		`class Cell{owner:Box<int64>;Read():int64{return boxRead(this.owner);}Use<T>(v:Box<int64>,n:int64,tag:T):T{boxWrite(v,n);return tag;}Default(v:Box<int64>,n:int64=this.Read()):int64{return boxRead(v)+n;}}function Fresh():{owner:Box<int64>,spare:Box<int64>}{return {owner:box(22),spare:box(99)};}function result():int64{const p=new Cell(box(20));const a=p.Use<int64>(Fresh().owner,p.Read(),42);return a+p.Default(Fresh().owner)-42;}`,
	}
}

const temporaryFieldScalarSource = `type Resource={owner:Box<int64>,spare:Box<int64>};function Fresh(n:int64):Resource{return {owner:box(n),spare:box(99)};}
class Counter{owner:Box<int64>;writes:int64=0;Read():int64{return boxRead(this.owner);}Update(v:Box<int64>,n:int64):void{boxWrite(v,n);boxWrite(this.owner,boxRead(v));this.writes++;}Adopt(v:Box<int64>,n:int64):void{this.owner=v;boxWrite(this.owner,n);this.writes++;}}
function Exercise(seed:int64):[4]int64{let p=new Counter(box(seed));for(let i=0;i<64;i++){p.Update(Fresh(0).owner,p.Read()+1);p.Update(Fresh(0).owner,p.Read()+1);p.Update(Fresh(0).owner,p.Read()-1);}const before=p.Read();p.Adopt(Fresh(0).owner,p.Read()+3);return [before,p.Read(),p.writes,p.Read()];}function result():int64{return 0;}`

func temporaryFieldMethodsBadSources() []string {
	return []string{
		temporaryFieldPrelude + `function result():int64{const p=Make(40);return p.Mutate(ResourceOf(0).owner,p.Read()+2);}`,
		temporaryFieldPrelude + `function Move(p:Cell):Cell{return p;}function result():int64{let p=Make(20);return p.Adopt(Move(p).owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);const r=ResourceOf(22);const n=p.Borrow(Forward(r).owner,boxRead(r.owner));return n;}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);const r=ResourceOf(22);p.Adopt(Forward(r).owner,p.Read());return boxRead(r.owner);}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);const r=ResourceOf(22);p.Adopt((true?r:ResourceOf(0)).owner,p.Read());return boxRead(r.owner);}`,
		temporaryFieldPrelude + `function Bad(r:Resource):int64{const p=Make(20);const view=boxRef(r.owner);const n=p.Borrow(Forward(r).owner,p.Read());return n+refRead(view).value;}function result():int64{return Bad(ResourceOf(22));}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);const r=ResourceOf(22);return p.Adopt(r.owner,p.Read());}`,
		temporaryFieldPrelude + `function result():int64{let p=Make(20);const r=ResourceOf(22);return p.Borrow(Forward(r).owner,p.Read())+boxRead(r.owner);}`,
	}
}
