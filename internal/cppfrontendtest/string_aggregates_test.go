package cppfrontendtest

import (
	"strings"
	"testing"
)

const stringAggregatesSource = `type Row={name:string,aliases:[2]string};
function Build(s:string):Row{return {name:s,aliases:[s,"tail"]};}
function Evaluate(x:int64):int64{
 const bytes:[3]uint8=[uint8(x),0,255];const text=stringFromBytes(bytes);
 let row=Build(text);const original=row;row.name="changed";row.aliases[0]="copy";
 assert(original.name==text);assert(original.aliases[0]==text);assert(row!=original);
 let nested=[original,row];const snapshot=nested;nested[0].aliases[1]="new";
 assert(snapshot[0].aliases[1]=="tail");assert(nested!=snapshot);
 const {name,...rest}=original;const [first,...remaining]=rest.aliases;
 assert(first==name);assert(remaining[0]=="tail");assert(original==Build(text));
 const reversed=toReversed(rest.aliases);const updated=withElement(reversed,0,"last");
 assert(updated[0]=="last");assert(reversed[0]=="tail");
 let total=0;for(const item of [name,remaining[0],updated[0]]){
  total+=len(item);for(let i=0;i<len(item);i++){total+=int64(item[i]);}
 }
 const empty:[0]string=[];assert(empty==empty);assert(len(toReversed(empty))==0);
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringAggregatesDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, stringAggregatesSource, func(x int64) int64 {
		var total int64
		for _, s := range []string{string([]byte{byte(x), 0, 255}), "tail", "last"} {
			total += int64(len(s))
			for i := 0; i < len(s); i++ {
				total += int64(s[i])
			}
		}
		return total
	})
}

const stringAggregateAlgorithmsSource = `function Wrap(s:string):string{return "["+s+"]";}
function Join(a:string,s:string):string{return a+s;}
function Evaluate(x:int64):int64{
 const b:[1]uint8=[uint8(x)];const text=stringFromBytes(b);
 const values=concat(repeat(text,2),["a",""]);
 const mapped=map(values,Wrap);
 const joined=reduce(mapped,Join,"");const backwards=reduceRight(slice(mapped,0,2),Join,"");
 assert(every(mapped,(s:string):boolean=>startsWith(s,"[")));
 assert(some(values,(s:string):boolean=>s==""));
 assert(findIndex(values,(s:string):boolean=>s=="")==3);
 assert(countIf(values,(s:string):boolean=>len(s)==1)==3);
 const empty:[0]string=[];const nilmap:(s:string)=>string=null;
 assert(len(map(empty,nilmap))==0);assert(reduce(empty,Join,"seed")=="seed");
 let total=len(joined)+len(backwards);for(let i=0;i<len(joined);i++){total+=int64(joined[i]);}
 return total;
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendStringAggregateAlgorithms(t *testing.T) {
	checkScalarLoopDifferential(t, stringAggregateAlgorithmsSource, func(x int64) int64 {
		text := string([]byte{byte(x)})
		values := []string{text, text, "a", ""}
		mapped := make([]string, len(values))
		for i, s := range values {
			mapped[i] = "[" + s + "]"
		}
		joined := strings.Join(mapped, "")
		backwards := mapped[1] + mapped[0]
		total := int64(len(joined) + len(backwards))
		for i := 0; i < len(joined); i++ {
			total += int64(joined[i])
		}
		return total
	})
}

func TestCPPFrontendStringAggregateRejections(t *testing.T) {
	for _, body := range []string{
		`const a=["x"];a[0]="y";`, `let a=["x"];a[0]=1;`,
		`let a=["x"];a[0]-="y";`, `let r={s:"x"};r.s*=2;`,
		`const r={s:"x"};r.s="y";`, `const a=repeat("x",4097);`,
		`const n=sizeOf<[1]string>();`, `const n=alignOf<{s:string}>();`,
		`const n=offsetOf<{s:string}>(s);`, `const n=bitCast<uint64>(["x"]);`,
	} {
		out, d, e := invoke(t, buildFrontend(t), `function result():int64{`+body+`return 0;}`)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted %s", body)
		}
	}
	for _, source := range []string{
		`export c function Bad(a:[1]{s:string}):void{}`,
		`export c function Bad():{s:string}{return {s:"x"};}`,
		`export c function Bad(a:[1]string):void{}`,
	} {
		out, d, e := invokeLibrary(t, buildFrontend(t), source)
		if e == nil || len(out) != 0 || d == "" {
			t.Fatalf("accepted string aggregate at the C ABI: %s", source)
		}
	}
}

func TestCPPFrontendStringAggregateTraps(t *testing.T) {
	for _, body := range []string{`let a=["x"];let i=1;return len(a[i]);`, `let a=[{s:"x"}];let i=-1;a[i].s="bad";return 0;`} {
		checkCPPFrontendTrap(t, `function result():int64{`+body+`}`)
	}
}
