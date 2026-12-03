package cppfrontendtest

import (
	"fmt"
	"strings"
)

func mapPairsSource(profiles []mapSnapshotProfile, explicit bool) string {
	var source strings.Builder
	for _, profile := range profiles {
		key, value := profile.key.name, profile.value.name
		pair := "[" + key + "," + value + "]"
		table := "Map<" + key + "," + value + ">"
		fmt.Fprintf(&source, "function Pairs%d(seed:uint64,n:uint32):{before:%s,roundtrip:%s,after:%s,saved:Array<%s>,copied:Array<%s>,visited:Array<%s>,changed:%s}{\n", profile.id, table, table, table, pair, pair, pair, table)
		fmt.Fprintf(&source, "const all:Array<%s>=[", pair)
		for i := 0; i < 5; i++ {
			if i > 0 {
				source.WriteByte(',')
			}
			fmt.Fprintf(&source, "[%s,%s]", profile.key.items[i], profile.value.items[i])
		}
		fmt.Fprintf(&source, `];
const input=slice(all,0,int64(n));
let table=mapFromPairs(input);
const before=table;
const saved=table["pairs"]();
const roundtrip=mapFromPairs(mapPairs(table));
const copied=map(saved,(entry:%s):%s=>entry);
let visited:Array<%s>=[];
`, pair, pair, pair)
		receiver := "table"
		if explicit {
			receiver = "mapPairs(table)"
		}
		fmt.Fprintf(&source, `for(const [key,value] of %s){
  visited=append(visited,[key,value]);
  table=mapDelete(table,key);
}
const missing=true;
const changed=mapFromPairs(arrayWrite(input,0,[%s,%s]).value);
return {before,roundtrip,after:table,saved,copied,visited,changed};
}
`, receiver, profile.key.items[4], profile.value.needle)
	}
	source.WriteString("function result():int64{return 42;}")
	return source.String()
}

func mapPairsExpected(profile mapSnapshotProfile, row mapSnapshotInput) []map[any]collectionValue {
	keys, values := profile.key.values(row.seed), profile.value.values(row.seed)
	before := map[any]collectionValue{}
	changed := map[any]collectionValue{}
	for i := uint32(0); i < row.n; i++ {
		before[keys[i].value] = values[i]
		if i == 0 {
			changed[keys[4].value] = profile.value.find(row.seed, true)
		} else {
			changed[keys[i].value] = values[i]
		}
	}
	return []map[any]collectionValue{before, before, {}, before, before, before, changed}
}

const mapPairsEffects = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Input(n:int64):Map<string,string>{
  Mark(1);let table=new Map<string,string>();
  if(n>0){table=mapSet(table,"a\0🐱","first-owned-012345678901234567890");}
  if(n>1){table=mapSet(table,"b","tail");}
  return table;
}
function Observe(n:int64):[3]int64 {
  Reset();let table=Input(n);let sum=0;
  for(const [key,value] of table){sum+=len(key)+len(value);table=mapDelete(table,key);}
  for(const [,value] of mapPairs(Input(n))){sum+=len(value);}
  Input(n).pairs();
  return [int64(Trace()),sum,len(table)];
}
function Nested():int64{
  let table=new Map<string,{count:int64,items:[2]int64}>();
  table=mapSet(table,"x",{count:2,items:[3,4]});
  let total=0;
  for(let [key,{count,items:[left,right]}] of table){
    key="updated";count+=1;left+=5;total+=len(key)+count+left+right;
  }
  return total+mapGet(table,"x").value.count;
}
function Labels():int64{
  const table=Input(2);let count=0;
  outer:for(const [key,value] of table){
    for(const [other,item] of table){
      count+=1;
      if(count<2){continue outer;}
      break outer;
    }
  }
  return count;
}
function Early():int64{
  let table=new Map<string,string>();table=mapSet(table,"only","owned-012345678901234567890");
  for(const [key,value] of table){return len(key)+len(value);}
  return 0;
}
function Shadow():int64{
  const mapPairs=(n:int64):int64=>n+1;
  const mapFromPairs=(n:int64):int64=>n+2;
  return mapPairs(3)+mapFromPairs(4);
}
function result():int64{return 42;}
`
