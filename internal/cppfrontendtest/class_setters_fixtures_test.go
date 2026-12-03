package cppfrontendtest

import "strings"

const classSetterDeclarations = `
function Plus(v:int64):int64{return v+3;}
function Minus(v:int64):int64{return v-2;}
type Meta={tag:int64,text:string};type Action=(v:int64)=>int64;
class State {
 n:int64;text:string;rows:Array<int64>;meta:Meta;apply:Action;
 get number():int64{return this.n;}
 set number(v:int64){if(v<0){this.n=-v;return;}this.n=v+1;}
 get word():string{return this.text;}
 set word(v:string):void{this.text=v+"!";}
 get values():Array<int64>{return this.rows;}
 set values(v:Array<int64>){this.rows=append(v,this.n);}
 get detail():Meta{return this.meta;}
 set detail(v:Meta){this.meta=v;this.meta.tag+=this.n;}
 get action():Action{return this.apply;}
 set action(v:Action){this.apply=v;}
 set checked(v:int64){const old=this.n;try{this.n=v;if(v<0){throw 7;}this.text="checked";}catch(e){this.n=old;return;}}
 Total():int64{return this.n+len(this.text)+len(this.rows)+this.meta.tag+len(this.meta.text)+(this.apply??Plus)(3);}
}
function Change(p:State,next:int64):State{p.number=next;p.word="helper";return p;}
`

func classSetterSource() string {
	var b strings.Builder
	b.WriteString(classSetterDeclarations)
	b.WriteString(`
function Evaluate(seed:int64):string{
 const n=seed%1000;const text="long-owned-abcdefghijklmnopqrstuvwxyz\0\xff"+formatInteger(seed);
 let p=new State(n,text,[n,n+1],{tag:n+2,text:text+"meta"},Plus);
 const before=p;const bound=p.Total;const saved=p.action;
 p.number=n-5;const first=p.number;p.word=text;p.values=[n+1,n+2];p.detail={tag:n+3,text:text+"detail"};p.action=Minus;
 const rows=p.values;const detail=p.detail;const snapshot=p;const changed=Change(p,n+7);
 let error:int64=0;try{p.checked=-1;}catch(e){error=e;}
 const failure=p;p["number"]=n+2;const next=p.number;const positive=(n<0?-n:n)+10;p.checked=positive;
 const values:Array<int64>=[before.number,before.Total(),bound(),first,snapshot.number,snapshot.Total(),len(rows),rows.read(0).value,rows.read(1).value,rows.read(2).value,detail.tag,changed.number,changed.Total(),(saved??Plus)(2),(snapshot.action??Plus)(2),failure.number,failure.Total(),error,next,p.number,p.Total()];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+before.word+"|"+snapshot.word+"|"+changed.word+"|"+failure.word+"|"+p.word+"|"+detail.text;
}
`)
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$N", f.name, "$LEFT", f.items[0], "$RIGHT", f.items[1]).Replace(`
class Cell_$N{state:$N;get value():$N{return this.state;}set value(v:$N){this.state=v;}Read():$N{return this.state;}}
function Typed_$N(seed:uint64):[5]$N{const left:$N=$LEFT;const right:$N=$RIGHT;let p=new Cell_$N(left);const before=p;const bound=p.Read;p.value=right;const copy=p.value;p["value"]=left;return [before.value,copy,p.value,bound(),before.value];}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}
