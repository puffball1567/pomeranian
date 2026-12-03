package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func arrayFindOracle[T any](values []T, predicate func(T, int64) bool, reverse bool) (T, bool) {
	var found T
	ok := false
	// Reverse selection chooses the final match, independently of generated
	// backwards short-circuit loops. Side-effecting predicates use a separate oracle.
	for i, value := range values {
		if predicate(value, int64(i)) {
			found, ok = value, true
			if !reverse {
				break
			}
		}
	}
	return found, ok
}

const arrayFindSource = `function Evaluate(x:int64):int64{
 const values=[x,x+1,x+2,x+3];const threshold=int64(uint64(x)%4);
 const predicate=(v:int64,i:int64):boolean=>i>=threshold;
 const first=find(values,predicate);const last=findLast(values,predicate);
 const none=find(values,(v:int64):boolean=>false);
 const empty:[0]int64=[];const nilPredicate:(v:int64)=>boolean=null;
 const absent=find(empty,nilPredicate);const absentLast=findLast(empty,nilPredicate);
 assert(!none.ok&&none.value==0);assert(!absent.ok&&absent.value==0);assert(!absentLast.ok&&absentLast.value==0);
 assert(findOr(empty,nilPredicate,x)==x);assert(findLastOr(empty,nilPredicate,x+1)==x+1);
 const saved=first;const fallback=findOr(values,(v:int64):boolean=>false,x+7);
 let copied=last;copied.value=x+20;assert(saved.value==first.value);
 return first.value+last.value+fallback+findOr(values,predicate,x+90)+findLastOr(values,predicate,x+90)+(first.ok?1:0)+(last.ok?2:0);
}function result():int64{return Evaluate(5);}`

func arrayFindScalarOracle(x int64) int64 {
	values := []int64{x, x + 1, x + 2, x + 3}
	threshold := int64(uint64(x) % 4)
	predicate := func(v, i int64) bool { return i >= threshold }
	first, ok := arrayFindOracle(values, predicate, false)
	last, lastOK := arrayFindOracle(values, predicate, true)
	total := first*2 + last*2 + x + 7
	if ok {
		total++
	}
	if lastOK {
		total += 2
	}
	return total
}

func TestCPPFrontendArrayFindDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, arrayFindSource, arrayFindScalarOracle)
}

func TestCPPFrontendArrayFindNativeMemory(t *testing.T) {
	checkValueMethodsNativeMemory(t, arrayFindSource, arrayFindScalarOracle)
}

const arrayFindValues = `function Evaluate(x:int64):string{
 const word=formatInteger(x)+"\0\xff";const values=[word,"tail",word+"!"];
 const needle=word;const first=find(values,(s:string):boolean=>s==needle);
 const last=findLast(values,(s:string,i:int64):boolean=>i!=1);
 const empty:[0]string=[];const absent=findLast(empty,(s:string):boolean=>true);
 assert(!absent.ok&&absent.value=="");
 const presentEmpty=find([""],(s:string):boolean=>true);assert(presentEmpty.ok&&presentEmpty.value=="");
 const rows=[{v:[word,"a"],flag:true},{v:["b",word],flag:false}];
 let selected=findLast(rows,(r:{v:[2]string;flag:boolean}):boolean=>true);
 const saved=selected;selected.value.v[0]="changed";assert(rows[1].v[0]=="b");
 const missing=find(rows,(r:{v:[2]string;flag:boolean}):boolean=>false);
 assert(!missing.ok&&!missing.value.flag&&missing.value.v==["",""]);
 const fallback=findOr(rows,(r:{v:[2]string;flag:boolean}):boolean=>false,{v:[word+"?","fallback"],flag:true});
 const found=findLastOr(rows,(r:{v:[2]string;flag:boolean}):boolean=>r.flag,{v:["bad","bad"],flag:false});
 return first.value+"|"+last.value+"|"+findOr(empty,(s:string):boolean=>true,word)+"|"+findLastOr(values,(s:string):boolean=>false,"default")+"|"+saved.value.v[0]+"|"+saved.value.v[1]+"|"+selected.value.v[0]+"|"+fallback.v[0]+"|"+found.v[0];
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendArrayFindValues(t *testing.T) {
	checkTemplateOutput(t, arrayFindValues, func(x int64) string {
		word := strconv.FormatInt(x, 10) + "\x00\xff"
		first, _ := arrayFindOracle([]string{word, "tail", word + "!"}, func(s string, i int64) bool { return s == word }, false)
		last, _ := arrayFindOracle([]string{word, "tail", word + "!"}, func(s string, i int64) bool { return i != 1 }, true)
		return strings.Join([]string{first, last, word, "default", "b", word, "changed", word + "?", word}, "|")
	}, false)
}

const arrayFindOrder = `import cpp {Reset,Calls,Add} from "demo";
function Values(x:int64):[3]int64{return [int64(Add(uint64(x),Calls())),int64(Add(uint64(x),Calls())),int64(Add(uint64(x),Calls()))];}
function Fallback(x:int64):int64{return int64(Add(uint64(x),Calls()));}
function Evaluate(x:int64):string{
 Reset();const threshold=int64(uint64(x)%4);
 const first=findOr(Values(x),(v:int64,i:int64):boolean=>{Add(0,0);return i>=threshold;},Fallback(x));const c1=Calls();
 const last=findLastOr(Values(x),(v:int64,i:int64):boolean=>{Add(0,0);return i>=threshold;},Fallback(x));const c2=Calls();
 const miss=find(Values(x),(v:int64):boolean=>{Add(0,0);return false;});const c3=Calls();
 const checked=findLast(Values(x),(v:int64,i:int64):boolean=>{Add(0,0);return i>=threshold;});
 const empty:[0]int64=[];const fallback=findOr(empty,(v:int64):boolean=>{Add(0,0);return true;},Fallback(x));
 return formatInteger(first)+","+formatInteger(c1)+","+formatInteger(last)+","+formatInteger(c2)+","+formatInteger(miss.value)+","+formatInteger(c3)+","+(checked.ok?"1":"0")+","+formatInteger(checked.value)+","+formatInteger(fallback)+","+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendArrayFindEvaluationOrder(t *testing.T) {
	checkTemplateOutput(t, arrayFindOrder, func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		values := func() []int64 {
			a := int64(add(uint64(x), count))
			b := int64(add(uint64(x), count))
			c := int64(add(uint64(x), count))
			return []int64{a, b, c}
		}
		threshold := int64(uint64(x) % 4)
		search := func(input []int64, reverse, never bool) (int64, bool) {
			for k := range input {
				i := k
				if reverse {
					i = len(input) - 1 - k
				}
				add(0, 0)
				if !never && int64(i) >= threshold {
					return input[i], true
				}
			}
			return 0, false
		}
		input := values()
		fallback := int64(add(uint64(x), count))
		first, ok := search(input, false, false)
		if !ok {
			first = fallback
		}
		c1 := count
		input = values()
		fallback = int64(add(uint64(x), count))
		last, ok := search(input, true, false)
		if !ok {
			last = fallback
		}
		c2 := count
		miss, _ := search(values(), false, true)
		c3 := count
		checked, ok := search(values(), true, false)
		fallback = int64(add(uint64(x), count))
		flag := 0
		if ok {
			flag = 1
		}
		return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d", first, c1, last, c2, miss, c3, flag, checked, fallback, count)
	}, true)
}

func TestCPPFrontendArrayFindFunctions(t *testing.T) {
	checkScalarLoopDifferential(t, `function Plus(x:int64):int64{return x+1;}function Twice(x:int64):int64{return x*2;}
function Evaluate(x:int64):int64{
 const calls=[Plus,Twice];const first=find(calls,(f:(x:int64)=>int64,i:int64):boolean=>i==0);
 const last=findLast(calls,(f:(x:int64)=>int64):boolean=>true);const missing=find(calls,(f:(x:int64)=>int64):boolean=>false);
 assert(first.ok&&last.ok&&!missing.ok);assert(missing.value==null);
 const nil:(x:int64)=>int64=null;const selectedNil=find([nil],(f:(x:int64)=>int64):boolean=>true);assert(selectedNil.ok&&selectedNil.value==null);
 const fallback=findOr(calls,(f:(x:int64)=>int64):boolean=>false,Plus);
 const chosen=findLastOr(calls,(f:(x:int64)=>int64,i:int64):boolean=>i==1,Plus);
 const rows=[[x,x+1],[x+2,x+3]];let row=find(rows,(v:[2]int64):boolean=>true);row.value[0]=99;assert(rows[0][0]==x);
 return first.value(x)+last.value(x)+fallback(x)+chosen(x)+row.value[1];
}function result():int64{return Evaluate(5);}`, func(x int64) int64 { return (x + 1) + (x * 2) + (x + 1) + (x * 2) + (x + 1) })
}
