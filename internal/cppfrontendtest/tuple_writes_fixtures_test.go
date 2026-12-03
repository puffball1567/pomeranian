package cppfrontendtest

import (
	"fmt"
	"strings"
)

func tupleWritesFiles() map[string]string {
	var source strings.Builder
	source.WriteString(`
function Replace<T extends comparable>(a:T,b:T):[T,T]{
 let pair:[T,T]=[a,b];const saved=pair;
 [pair[0],pair[1]]=[pair[1],pair[0]];
 pair[1]=saved[0];return pair;
}
`)
	for _, fixture := range collectionFixtures() {
		typ := fixture.name
		a := strings.ReplaceAll(fixture.items[0], "seed", "x")
		b := strings.ReplaceAll(fixture.items[0], "seed", "y")
		fmt.Fprintf(&source, `
function Run%s(x:uint64,y:uint64):[%s,%s,%s,%s,%s,%s,%s,%s,%s,%s]{
 const a:%s=%s;const b:%s=%s;
 let pair:[%s,%s]=[a,b];const saved=pair;
 pair[0]=b;pair[1]=a;
 let rows:[2][%s,%s]=[[a,b],[b,a]];
 rows[1][0]=a;rows[0][1]=b;
 let box={pair,rows};box.pair[0]=a;
 [box.rows[1][1],box.pair[1]]=[b,b];
 const changed=Replace(a,b);
 return [saved[0],saved[1],pair[0],pair[1],box.pair[0],box.pair[1],box.rows[1][0],box.rows[1][1],changed[0],changed[1]];
}
`, typ, typ, typ, typ, typ, typ, typ, typ, typ, typ, typ, typ, a, typ, b, typ, typ, typ, typ)
	}
	source.WriteString(`function result():int64{return 42;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

// The Go reference updates independently stored values and snapshots.
func tupleWritesOracle(a, b collectionValue) []collectionValue {
	pair := [2]collectionValue{a, b}
	saved := pair
	pair[0], pair[1] = b, a
	rows := [2][2]collectionValue{{a, b}, {b, a}}
	rows[1][0], rows[0][1] = a, b
	box := struct {
		pair [2]collectionValue
		rows [2][2]collectionValue
	}{pair, rows}
	box.pair[0] = a
	box.rows[1][1], box.pair[1] = b, b
	changed := [2]collectionValue{a, b}
	original := changed
	changed[0], changed[1] = changed[1], changed[0]
	changed[1] = original[0]
	return []collectionValue{saved[0], saved[1], pair[0], pair[1], box.pair[0], box.pair[1], box.rows[1][0], box.rows[1][1], changed[0], changed[1]}
}

const tupleWritesEffects = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Index(mark:int64):int64{Mark(mark);return 0;}
function Value(n:int64,mark:int64):int64{Mark(mark);return n;}
function Flag(mark:int64):boolean{Mark(mark);return true;}
function Callback(mark:int64):(n:int64)=>int64{Mark(mark);return (n:int64):int64=>n+1;}
function Observe(n:int64):[7]int64{
 Reset();
 let rows:[1][int64,boolean,[1]int64,(n:int64)=>int64]=[[n,false,[n],null]];
 rows[Index(1)][0]=Value(n+1,2);
 rows[Index(3)][2][Index(4)]+=Value(2,5);
 rows[Index(6)][1]||=Flag(7);
 rows[Index(8)][1]||=Flag(9);
 rows[Index(1)][1]&&=false;
 rows[Index(2)][1]&&=Flag(3);
 rows[Index(4)][3]??=Callback(5);
 rows[Index(6)][3]??=Callback(7);
 const saved=rows;
 [rows[Index(7)][0],rows[Index(8)][2][Index(9)]]=[Value(n+3,1),Value(n+4,2)];
 return [int64(Trace()),rows[0][0],rows[0][2][0],saved[0][0],saved[0][2][0],rows[0][1]?1:0,rows[0][3](n)];
}
function result():int64{return 42;}
`

const tupleWritesFreestanding = `
function Evaluate(n:int64):int64{
 let rows:[1][int64,int64]=[[n,1]];
 rows[0][0]+=rows[0][1];
 rows[0][1]++;--rows[0][1];
 [rows[0][0],rows[0][1]]=[rows[0][1],rows[0][0]];
 return rows[0][1];
}
function result():int64{return Evaluate(41);}
`
