package cppfrontendtest

import (
	"fmt"
	"strings"
)

const refSelectionMain = `
import {Fresh} from "./resources.kirsrc";
import {ReadView,Forward,Guard} from "./views.kirsrc";
function ReadChoice(flag:boolean,a:Ref<int64>,b:Ref<int64>):int64{const selected=flag?a:b;return ReadView(selected);}
function EvaluateSelect(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let r=Fresh(n);let s=Fresh(n+10);let trace=Fresh(0);
 const oldLabel=r.label;let first=0;let aliasValue=0;let optional=0;let opposite=0;let nested=0;let same=0;let equalR=0;let equalS=0;let present=0;let missing=0;let guarded=0;let forward=0;let selectedParam=0;let immediate=0;
 {
  const empty:Ref<int64>=null;
  const view=Guard(trace,flag)?boxRef(r.owner):(Guard(trace,!flag)?boxRef(s.owner):empty);
  const alias=view;const nullable=flag?alias:empty;const inverse=flag?empty:boxRef(s.second);
  const inner=flag?(n>0?boxRef(r.second):alias):boxRef(s.second);
  first=ReadView(view);aliasValue=ReadView(alias);optional=ReadView(nullable);opposite=ReadView(inverse);nested=ReadView(inner);
  same=refEqual(view,alias)?1:0;equalR=refEqual(view,boxRef(r.owner))?1:0;equalS=refEqual(view,boxRef(s.owner))?1:0;
  present=refHas(nullable)?1:0;missing=refEqual(flag?empty:empty,empty)?1:0;
  guarded=refHas(nullable)&&ReadView(flag?alias:empty)>0?1:0;
  forward=Forward(flag?alias:boxRef(s.second));selectedParam=ReadChoice(flag,boxRef(r.second),boxRef(s.second));
  immediate=refRead(flag?boxRef(r.owner):boxRef(s.owner)).value;
 }
 r.owner=box(n+40);s.owner=box(n+50);r.tag++;s.tag++;
 const after=ReadView(flag?boxRef(r.owner):boxRef(s.owner));r.owner=box(n+60);s.owner=box(n+70);
 const moved={...r};
 const callback=(v:int64):int64=>{let a=Fresh(v);let b=Fresh(v+1);let old=0;{const ref=v>=0?boxRef(a.owner):boxRef(b.owner);old=ReadView(ref);}a.owner=box(v+3);b.owner=box(v+4);return old+boxRead(a.owner)+boxRead(b.owner);};
 const values:[22]int64=[first,aliasValue,optional,opposite,nested,same,equalR,equalS,present,missing,guarded,forward,selectedParam,immediate,trace.tag,after,boxRead(moved.owner),boxRead(s.owner),moved.tag,s.tag,callback(n),callback(-n)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+oldLabel+"|"+s.label+"|"+moved.items.map((v:int64):string=>formatInteger(v)).join(",");
}function result():int64{return 0;}`

func refSelectionFiles() map[string]string {
	var source strings.Builder
	source.WriteString(refSelectionMain)
	for _, f := range collectionFixtures()[:9] {
		value := f.name + "(seed)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			value = "seed>=0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function TypedSelect%s(seed:int64):[6]int64{
 const flag=seed%%2==0;const r={owner:box(%s),other:box(%s)};
 const left=boxRef(r.owner);const right=boxRef(r.other);const empty:Ref<%s>=null;
 const selected=flag?left:right;const alias=selected;const optional=flag?selected:empty;
 return [%s,refHas(optional)?1:0,refEqual(alias,left)?1:0,refEqual(alias,right)?1:0,%s,refEqual(flag?empty:empty,empty)?1:0];
}`, f.name, value, value, f.name, asInteger("refRead(selected).value"), asInteger("refRead(optional).value"))
	}
	helpers := fieldRefHelpers + `
export function Guard(trace:Resource,flag:boolean):boolean{trace.tag++;return flag;}`
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "views.kirsrc": helpers}
}
