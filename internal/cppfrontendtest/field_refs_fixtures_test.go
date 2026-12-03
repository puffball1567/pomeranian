package cppfrontendtest

import (
	"fmt"
	"strings"
)

const fieldRefHelpers = `
type Resource={owner:Box<int64>,second:Box<int64>,gate:Box<boolean>,tag:int64,label:string,data:[2]int64,meta:{ok:boolean,text:string},items:Array<int64>,lookup:Map<string,int64>};
export function ReadView(v:Ref<int64>):int64{return refRead(v).value;}
export function Forward(v:Ref<int64>):int64{return ReadView(v);}
export function Observe(r:Resource):int64{const view=boxRef(r.owner);return ReadView(view)+r.tag;}
export function MutateOther(v:Ref<int64>,r:Resource):int64{r.owner=box(ReadView(v)+7);r.tag++;return boxRead(r.owner);}`

const fieldRefMain = `
import {Fresh} from "./resources.kirsrc";
import {ReadView,Forward,Observe,MutateOther} from "./views.kirsrc";
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let r=Fresh(n);let s=Fresh(n+10);const t=Fresh(n);
 const label=r.label;
 let observed=0;let copied=0;let other=0;let same=0;let different=0;let differentField=0;let present=0;let missingValue=0;let nullSame=0;let snapshot=0;let nested=0;let independent=0;let gate=0;let lazy=0;let andValue=0;let orValue=0;let during=0;
 {
  const view=boxRef(r.owner);const alias=view;const second=boxRef(r.second);const foreign=boxRef(t.owner);const missing:Ref<int64>=null;
  observed=ReadView(view);copied=Forward(alias);other=ReadView(second);
  same=refEqual(view,alias)?1:0;different=refEqual(view,foreign)?1:0;differentField=refEqual(view,second)?1:0;
  present=refHas(view)?1:0;missingValue=ReadView(missing);nullSame=refEqual(missing,null)?1:0;
  const found=refRead(view);snapshot=found.value;
  {const copy=alias;nested=ReadView(copy);}
  independent=MutateOther(view,s);const boolView=boxRef(r.gate);gate=refRead(boolView).value?1:0;
  lazy=flag?ReadView(view):ReadView(second);andValue=refHas(view)&&ReadView(view)>0?1:0;orValue=refHas(missing)||ReadView(second)>0?1:0;
  during=Observe(r);
 }
 r.owner=box(n+20);r.tag+=2;const after=Observe(r);
 const immediate=ReadView(boxRef(r.owner));r.owner=box(n+30);
 r.tag+=ReadView(boxRef(r.owner));const moved={...r};const movedValue=Observe(moved);
 const callback=(v:int64):int64=>{let local=Fresh(v);let old=0;{const view=boxRef(local.owner);old=ReadView(view);}local.owner=box(v+9);return old+boxRead(local.owner);};const callbacks:[2]int64=[n,-n].map(callback);
 const values:[25]int64=[observed,copied,other,same,different,differentField,present,missingValue,nullSame,snapshot,nested,independent,gate,lazy,andValue,orValue,during,after,immediate,movedValue,s.tag,callbacks[0],callbacks[1],boxRead(s.owner),mapGet(moved.lookup,"key\0").value];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+label+"|"+moved.label+"|"+s.meta.text+"|"+moved.items.map((v:int64):string=>formatInteger(v)).join(",");
}function result():int64{return 0;}`

func fieldRefFiles() map[string]string {
	var source strings.Builder
	source.WriteString(fieldRefMain)
	for _, f := range collectionFixtures()[:9] {
		value := f.name + "(seed)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			value = "seed>=0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function Read%s(v:Ref<%s>):%s{return refRead(v).value;}
function Typed%s(seed:int64):[5]int64{
 const r={owner:box(%s),other:box(%s)};const view=boxRef(r.owner);const alias=view;const other=boxRef(r.other);const empty:Ref<%s>=null;
 return [%s,refHas(view)?1:0,refEqual(view,alias)?1:0,refEqual(view,other)?1:0,%s];
}`, f.name, f.name, f.name, f.name, value, value, f.name, asInteger("Read"+f.name+"(view)"), asInteger("Read"+f.name+"(empty)"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "views.kirsrc": fieldRefHelpers}
}
