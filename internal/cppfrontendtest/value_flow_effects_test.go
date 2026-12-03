package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

const valueFlowEffects = `
import cpp {Record,Next} from "output";
function Condition(flag:boolean):boolean{Record(1);return flag;}
function Make(tag:int64,n:int64):Map<string,Array<string>>{
  Record(tag);return mapSet(new Map<string,Array<string>>(),"row",[formatInteger(n)+"\0🐱-012345678901234567890"]);
}
function A():Map<string,Array<string>>{return mapSet(new Map<string,Array<string>>(),"row",["factory-a"]);}
function B():Map<string,Array<string>>{return mapSet(new Map<string,Array<string>>(),"row",["factory-b"]);}
function Text(value:string):void{Record(len(value));for(let i=0;i<len(value);i+=1){Record(int64(value[i]));}}
function Table(table:Map<string,Array<string>>):void{
  const row=mapGet(table,"row");Record(len(table));Record(row.ok?1:0);Record(len(row.value));for(const s of row.value){Text(s);}
}
function Finish(table:Map<string,Array<string>>,factory:()=>Map<string,Array<string>>):void{
  Table(table);Record(factory==null?0:1);Table((factory??A)());
}
function Raise(n:int64):void{if(n<0){throw n;}Record(6);}
function Run(n:int64,flag:boolean):int64{
  let selected=Condition(flag)?Make(2,n):Make(3,n+1);
  let factory:()=>Map<string,Array<string>>=flag?A:B;
  defer Finish(selected,factory);
  selected=mapSet(selected,"row",["changed"]);
  {defer Finish(selected,factory);factory=null;Record(4);}
  for(let i=0;i<3;i+=1){defer Finish(Make(10+i,i),factory);if(i==1){continue;}if(flag&&i==2){break;}Record(20+i);}
  try{defer Finish(Make(5,n),factory);Raise(n);Record(7);}catch(e){Record(e);}
  const discarded:Array<Map<string,Array<string>>>=[selected];
  append(discarded,Make(8,n));
  return Next(n);
}
function result():int64{return Run(1,true);}
`

func valueFlowEffectsExpected(n int64, flag bool) string {
	var out strings.Builder
	record := func(n int64) { fmt.Fprintf(&out, "%d;", uint64(n)) }
	text := func(s string) { deferredWriteValue(&out, collectionToken(s)) }
	makeRow := func(tag, n int64) []string {
		record(tag)
		return []string{fmt.Sprint(n) + "\x00🐱-012345678901234567890"}
	}
	table := func(row []string) {
		record(1)
		record(1)
		record(int64(len(row)))
		for _, s := range row {
			text(s)
		}
	}
	finish := func(row []string, present, b bool) {
		table(row)
		record(int64(boolDigit(present)))
		if b {
			table([]string{"factory-b"})
		} else {
			table([]string{"factory-a"})
		}
	}
	func() {
		record(1)
		var row []string
		if flag {
			row = makeRow(2, n)
		} else {
			row = makeRow(3, n+1)
		}
		defer finish(append([]string(nil), row...), true, !flag)
		func() {
			defer finish([]string{"changed"}, true, !flag)
			record(4)
		}()
		for i := int64(0); i < 3; i++ {
			func() {
				defer finish(makeRow(10+i, i), false, false)
				if i == 1 || flag && i == 2 {
					return
				}
				record(20 + i)
			}()
			if flag && i == 2 {
				break
			}
		}
		func() {
			defer finish(makeRow(5, n), false, false)
			if n >= 0 {
				record(6)
				record(7)
			}
		}()
		if n < 0 {
			record(n)
		}
		makeRow(8, n)
		record(n + 100)
	}()
	fmt.Fprintf(&out, "%d|\n", n+1)
	return out.String()
}

func testAutomaticValueFlowEffects(t *testing.T) {
	m, cpp := deferredNative(t, valueFlowEffects)
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Run" {
			symbol = f.Symbol
		}
	}
	h := fmt.Sprintf("\nint main(){std::int64_t n;int flag;while(std::cin>>n>>flag){const auto value=%s(n,flag!=0);std::cout<<value<<\"|\\n\";}}", symbol)
	var input, want strings.Builder
	for i := 0; i < 128; i++ {
		n, flag := int64(i%35)-17, i%2 == 0
		fmt.Fprintln(&input, n, boolDigit(flag))
		want.WriteString(valueFlowEffectsExpected(n, flag))
	}
	checkMapNativeModes(t, append(deferredFullTraceCPP(cpp), []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("128 rows: only the selected Map branch executes, condition/arguments run once, independent captures retain function targets, LIFO cleanup covers loops/continue/break/handled errors/return; discarded append results retain effects and release storage")
}
