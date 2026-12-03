package cppfrontendtest

import (
	"fmt"
	"strings"
)

const valueFlowPacket = `{table:Map<string,Array<T>>,rows:Array<Map<string,T>>,fn:(a:T,b:T)=>T}`

const valueFlowTemplate = `
import cpp {Record} from "output";
function First<T extends comparable>(a:T,b:T):T{return a;}
function Last<T extends comparable>(a:T,b:T):T{return b;}
function Pick<T extends comparable>(flag:boolean,a:Map<string,T>,b:Map<string,T>):Map<string,T>{
  return flag?a:b;
}
function Retain<T extends comparable>(p:$P,a:T,b:T,observe:(v:T)=>void):void{
  Record(len(p.table));
  const row=mapGet(p.table,"row");Record(row.ok?1:0);Record(len(row.value));
  for(const v of row.value){observe(v);}
  Record(len(p.rows));
  for(const table of p.rows){
    const item=mapGet(table,"leaf");Record(len(table));Record(item.ok?1:0);observe(item.value);
  }
  Record(p.fn==null?0:1);observe((p.fn??First<T>)(a,b));
}
function Schedule<T extends comparable>(p:$P,a:T,b:T,observe:(v:T)=>void):void{
  defer Retain<T>(p,a,b,observe);
}
export function Observe<T extends comparable>(a:T,b:T,flag:boolean,observe:(v:T)=>void):int64{
  let left=mapSet(new Map<string,T>(),"leaf",a);
  let right=mapSet(new Map<string,T>(),"leaf",b);
  let chosen=Pick(flag,left,right);const saved=chosen;
  chosen=mapSet(chosen,"leaf",b);
  let p:$P={table:flag?mapSet(new Map<string,Array<T>>(),"row",[a,b]):new Map<string,Array<T>>(),rows:[saved,chosen],fn:flag?First<T>:Last<T>};
  defer Retain<T>(p,a,b,observe);
  p.table=mapSet(p.table,"row",[b]);p.rows=append(p.rows,left);p.fn=Last<T>;
  defer Retain<T>(p,b,a,observe);
  {
    const temporary:$P={table:new Map<string,Array<T>>(),rows:[Pick(!flag,left,right)],fn:null};
    defer Retain<T>(temporary,a,b,observe);Record(71);
  }
  Schedule<T>(p,a,b,observe);
  left=mapSet(left,"leaf",b);right=mapSet(right,"leaf",a);p.rows=[];p.fn=null;
  return len(chosen);
}
`

func valueFlowCore() string {
	return strings.ReplaceAll(valueFlowTemplate, "$P", valueFlowPacket)
}

func valueFlowFiles() map[string]string {
	var main strings.Builder
	main.WriteString(`import cpp {Record} from "output";import {Observe} from "./core.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&main, "function Print%s(value:%s):void{", f.name, f.name)
		switch f.name {
		case "string":
			main.WriteString("Record(len(value));for(let i=0;i<len(value);i+=1){Record(int64(value[i]));}")
		case "boolean":
			main.WriteString("Record(value?1:0);")
		case "float32":
			main.WriteString("Record(int64(bitCast<uint32>(value)));")
		case "float64":
			main.WriteString("Record(int64(bitCast<uint64>(value)));")
		default:
			main.WriteString("Record(int64(value));")
		}
		fmt.Fprintf(&main, "}function Run%s(x:uint64,y:uint64,flag:boolean):int64{const a:%s=%s;const b:%s=%s;return Observe(a,b,flag,Print%s);}", f.name, f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"), f.name)
	}
	main.WriteString(`function result():int64{return Runint64(20,22,true);}`)
	return map[string]string{"core.kirsrc": valueFlowCore(), "api.kirsrc": `export {Observe} from "./core.kirsrc";`, "main.kirsrc": strings.ReplaceAll(main.String(), `from "./core.kirsrc"`, `from "./api.kirsrc"`)}
}
