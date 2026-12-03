package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const booleanOwningSource = `function Seed(x:int64):[3]boolean{return [(x<0)!=(Next()%2==0),Next()%2==0,Next()%2==0];}
function Read():[3]boolean{return [Next()%2==0,Next()%2==0,Next()%2==0];}
function Evaluate(x:int64):string{
 const word="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(x)+"\0\xff";
 const original=[word,"tail",word+"?"];
 const rows=[[word,"a"],["b",word+"?"],["c","d"]];let text="";
 for(let m=0;m<3;m++){const mode=int32(m);for(let c=0;c<2;c++){const code=c!=0;
  const scalar=Word(word,word+"!",code,mode);assert(scalar.status==code&&scalar.value==(m==1?word:word+"!"));
  const a=AWords(original,word+"!",code,mode);const d=DWords(original,word+"!",code,mode);let f=FWords(original,word+"!",code,mode);
  const expected=[m==1?word:word+"!",m==0?word+"!":"tail",m==0?word+"!":word+"?"];
  assert(a.status==code&&a.value==expected&&a==d&&d==f);const saved=f;f.status=!code;f.value[0]="changed";
  assert(saved.status==code&&saved.value==expected&&original==[word,"tail",word+"?"]);
  const dr=DRows(rows,[word+"!","new"],code,mode);let fr=FRows(rows,[word+"!","new"],code,mode);assert(dr==fr&&fr.status==code);
  const expectedRows=[m==1?rows[0]:[word+"!","new"],m==0?[word+"!","new"]:rows[1],m==0?[word+"!","new"]:rows[2]];
  assert(fr.value==expectedRows);const keep=fr;fr.value[0][0]="modified";assert(keep.value==expectedRows&&rows[0][0]==word);
  text+=Flag(scalar.status)+scalar.value+"|"+Flag(saved.status)+saved.value[0]+"|"+saved.value[1]+"|"+saved.value[2]+"|"+f.value[0]+"|";
  for(const row of keep.value){for(const v of row){text+=v+"|";}}
 }}
 Reset();const changed=Ordered(Seed(x),Read(),Next()%2==0);const c1=Calls();Ordered(Seed(x),Read(),Next()%2==0);const c2=Calls();
 const empty:[0]boolean=[];const e=DSize0(empty,false,false,int32(2));FSize0(empty,true,true,int32(0));const c3=Calls();assert(e.status==false&&len(e.value)==0);
 const flags=[x<0,true,x==0];const alias=Ordered(flags,flags,false);assert(alias.status==false&&alias.value==[!(x<0),true,x<0]&&flags==[x<0,true,x==0]);
 return text+Flag(changed.status)+Bits(changed.value)+":"+formatInteger(c1)+","+formatInteger(c2)+","+formatInteger(c3)+":"+Flag(alias.status)+Bits(alias.value)+":"+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`

func booleanOwningOracle(x int64) string {
	word := strings.Repeat("0123456789abcdef", 4) + strconv.FormatInt(x, 10) + "\x00\xff"
	var text strings.Builder
	for mode := 0; mode < 3; mode++ {
		for c := 0; c < 2; c++ {
			code := c != 0
			scalar := word
			if mode != 1 {
				scalar = word + "!"
			}
			values := [3]string{word, "tail", word + "?"}
			if mode != 1 {
				values[0] = word + "!"
			}
			if mode == 0 {
				values[1], values[2] = word+"!", word+"!"
			}
			text.WriteString(boolFlag(code) + scalar + "|" + boolFlag(code) + values[0] + "|" + values[1] + "|" + values[2] + "|changed|")
			rows := [3][2]string{{word, "a"}, {"b", word + "?"}, {"c", "d"}}
			if mode != 1 {
				rows[0] = [2]string{word + "!", "new"}
			}
			if mode == 0 {
				rows[1], rows[2] = rows[0], rows[0]
			}
			for _, row := range rows {
				for _, v := range row {
					text.WriteString(v)
					text.WriteByte('|')
				}
			}
		}
	}
	var count uint64
	next := func() uint64 { count++; return count }
	seed := func() [3]bool {
		a := (x < 0) != (next()%2 == 0)
		b := next()%2 == 0
		c := next()%2 == 0
		return [3]bool{a, b, c}
	}
	read := func() [3]bool { a := next()%2 == 0; b := next()%2 == 0; c := next()%2 == 0; return [3]bool{a, b, c} }
	ordered := func(a, input [3]bool) [3]bool { count++; a[0] = !input[0]; a[2] = input[0]; return a }
	a, input := seed(), read()
	code := next()%2 == 0
	changed := ordered(a, input)
	c1 := count
	a, input = seed(), read()
	next()
	ordered(a, input)
	c2 := count
	count += 2
	c3 := count
	flags := [3]bool{x < 0, true, x == 0}
	alias := ordered(flags, flags)
	fmt.Fprintf(&text, "%s%s:%d,%d,%d:%s%s:%d", boolFlag(code), boolBits(changed), c1, c2, c3, "0", boolBits(alias), count)
	return text.String()
}

func TestCPPFrontendBooleanOwningAndOrder(t *testing.T) {
	checkMutableNativeOutput(t, booleanImports()+booleanFormatSource+booleanOwningSource, booleanBindings(), "testdata/inout_status.c", "testdata/boolean_api.cpp", booleanOwningOracle)
}

func TestCPPFrontendBooleanCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, booleanBindings()), booleanImports()+booleanFormatSource+booleanOwningSource)
}
