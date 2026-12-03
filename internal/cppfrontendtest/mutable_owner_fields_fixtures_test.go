package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
)

const mutableOwnerFieldHelpers = `
type Resource={owner:Box<int64>,second:Box<int64>,gate:Box<boolean>,tag:int64,label:string,data:[2]int64,meta:{ok:boolean,text:string},items:Array<int64>,lookup:Map<string,int64>};
export function Add(p:Box<int64>,delta:int64):int64{boxWrite(p,boxRead(p)+delta);return boxRead(p);}
export function Update(r:Resource,delta:int64):int64{
 const first=Add(r.owner,delta);boxWrite(r.second,boxRead(r.second)+first);boxWrite(r.gate,!boxRead(r.gate));
 return first+boxRead(r.second)+(boxRead(r.gate)?1:0);
}
export function Forward(r:Resource,delta:int64):int64{return Update(r,delta);}
export function Recursive(r:Resource,depth:int64,delta:int64):int64{if(depth<=0){return Forward(r,delta);}return Recursive(r,depth-1,delta);}
export function FreshAfter(p:Box<int64>):Box<int64>{Add(p,1);return box(boxRead(p)+1);}
export function TakeAfter(r:Resource):Resource{boxWrite(r.owner,boxRead(r.owner)+5);return r;}
export function Pair(a:Box<int64>,b:Box<int64>):int64{const first=Add(a,2);const second=Add(b,3);return first+second;}`

const mutableOwnerFieldMain = `
import {Fresh,Read} from "./resources.kirsrc";
import {Add,Forward,Recursive,FreshAfter,TakeAfter,Pair} from "./updates.kirsrc";
function Evaluate(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let r=Fresh(n);let s=Fresh(n+10);
 const label=r.label;const data=r.data;const items=r.items;const lookup=r.lookup;
 const first=Forward(r,3);const second=Recursive(r,2,4);
 const chosen=flag?Add(r.owner,5):Add(s.second,6);
 const andResult=flag&&Add(r.owner,7)>0;const orResult=flag||Add(r.second,8)>0;
 const clone=flag?FreshAfter(r.owner):FreshAfter(s.owner);
 const paired=Pair(r.owner,s.owner);
 const rebuilt={...r,tag:n+100};const taken=TakeAfter(s);
 let scoped=0;{let local=Fresh(n+20);scoped=Add(local.owner,9);}
 const cb=(v:int64):int64=>{let local=Fresh(v);return Add(local.owner,1);};const callbacks:[2]int64=[n,-n].map(cb);
 const values:[20]int64=[first,second,chosen,andResult?1:0,orResult?1:0,boxRead(clone),paired,Read(rebuilt.owner),Read(rebuilt.second),boxRead(rebuilt.gate)?1:0,rebuilt.tag,Read(taken.owner),Read(taken.second),scoped,callbacks[0],callbacks[1],data[0],mapGet(lookup,"key\0").value,rebuilt.data[1],len(items)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+label+"|"+rebuilt.label+"|"+taken.meta.text+"|"+items.map((v:int64):string=>formatInteger(v)).join(",");
}
function result():int64{return 0;}`

func mutableOwnerFieldFiles() map[string]string {
	var source strings.Builder
	source.WriteString(mutableOwnerFieldMain)
	for _, f := range collectionFixtures()[:9] {
		left, right := f.name+"(seed)", f.name+"(seed+1)"
		asInteger := func(v string) string { return "int64(" + v + ")" }
		if f.name == "boolean" {
			left, right = "seed>=0", "seed<0"
			asInteger = func(v string) string { return "(" + v + "?1:0)" }
		}
		fmt.Fprintf(&source, `
function Set%s(p:Box<%s>,v:%s):void{boxWrite(p,v);}
function Typed%s(seed:int64):[4]int64{
 let r={owner:box(%s),tag:seed};const before=boxRead(r.owner);
 boxWrite(r.owner,%s);const direct=boxRead(r.owner);
 Set%s(r.owner,%s);const forwarded=boxRead(r.owner);
 const moved={...r};return [%s,%s,%s,moved.tag];
}`, f.name, f.name, f.name, f.name, left, right, f.name, left, asInteger("before"), asInteger("direct"), asInteger("forwarded"))
	}
	return map[string]string{"main.kirsrc": source.String(), "resources.kirsrc": ownerProjectionHelpers, "updates.kirsrc": mutableOwnerFieldHelpers}
}

func handwrittenMutableOwnerFields(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	r, s := projectionReferenceFresh(n), projectionReferenceFresh(n+10)
	update := func(v *projectionReferenceResource, delta int64) int64 {
		v.owner += delta
		v.second += v.owner
		v.gate = !v.gate
		gate := int64(0)
		if v.gate {
			gate = 1
		}
		return v.owner + v.second + gate
	}
	first := update(&r, 3)
	second := update(&r, 4)
	var chosen int64
	if flag {
		r.owner += 5
		chosen = r.owner
	} else {
		s.second += 6
		chosen = s.second
	}
	andResult, orResult := int64(0), int64(0)
	if flag {
		r.owner += 7
		if r.owner > 0 {
			andResult = 1
		}
		orResult = 1
	} else {
		r.second += 8
		if r.second > 0 {
			orResult = 1
		}
	}
	var clone int64
	if flag {
		r.owner++
		clone = r.owner + 1
	} else {
		s.owner++
		clone = s.owner + 1
	}
	r.owner += 2
	s.owner += 3
	paired := r.owner + s.owner
	r.tag = n + 100
	s.owner += 5
	gate := int64(0)
	if r.gate {
		gate = 1
	}
	values := []int64{first, second, chosen, andResult, orResult, clone, paired, r.owner, r.second, gate, r.tag, s.owner, s.second, n + 29, n + 1, -n + 1, n + 3, n + 7, n + 4, 2}
	text := make([]string, len(values))
	for i, v := range values {
		text[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(r.items))
	for i, v := range r.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(text, "|") + "|" + r.label + "|" + r.label + "|" + s.metaText + "|" + strings.Join(items, ",")
}
