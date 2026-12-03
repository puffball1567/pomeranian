package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

type stringSearchResult struct {
	first, last              int64
	includes, prefix, suffix bool
}

// Deliberately scan byte positions rather than reproducing std::string's
// find/rfind calls. A reverse position limits match starts, not match ends.
func stringPositionOracle(text, needle string, position int64) stringSearchResult {
	n := int64(len(text))
	if position < 0 {
		position = 0
	} else if position > n {
		position = n
	}
	result := stringSearchResult{first: -1, last: -1}
	for i := int64(0); i <= n-int64(len(needle)); i++ {
		if text[i:i+int64(len(needle))] != needle {
			continue
		}
		if i >= position && result.first < 0 {
			result.first = i
		}
		if i <= position {
			result.last = i
		}
		if i == position {
			result.prefix = true
		}
		if i+int64(len(needle)) == position {
			result.suffix = true
		}
	}
	result.includes = result.first >= 0
	return result
}

func (r stringSearchResult) String() string {
	flag := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d;", r.first, r.last, flag(r.includes), flag(r.prefix), flag(r.suffix))
}

const stringSearchPositionSource = `function Evaluate(x:int64):string{
 const byte=stringFromBytes([uint8(x)]);const text=byte+"ababa\0\xff日本"+byte+"aba";
 const texts=[text,"","aaaa","a\0b\0","\x01\x23"];
 const needles=["","a","aba","aa","\0","\xff","日本",byte,text,text+"!","\x12"];
 const positions=[x,int64(-9223372036854775808),int64(9223372036854775807),int64(-1),int64(0),int64(1),int64(2),int64(3),len(text)-1,len(text),len(text)+1];
 let out="";
 for(const input of texts){for(const needle of needles){for(const p of positions){
  out+=formatInteger(indexOf(input,needle,p))+","+formatInteger(lastIndexOf(input,needle,p))+","+(includes(input,needle,p)?"1":"0")+","+(startsWith(input,needle,p)?"1":"0")+","+(endsWith(input,needle,p)?"1":"0")+";";
 }}}
 assert(lastIndexOf("ababa","aba",2)==2);
 assert(lastIndexOf("ababa","aba",1)==0);
 assert(endsWith("abcdef","cd",4));assert(!endsWith("abcdef","cd",3));
 return out;
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendStringSearchPositionDifferential(t *testing.T) {
	checkTemplateOutput(t, stringSearchPositionSource, func(x int64) string {
		b := string([]byte{byte(x)})
		text := b + "ababa\x00\xff日本" + b + "aba"
		var out strings.Builder
		for _, input := range []string{text, "", "aaaa", "a\x00b\x00", "\x01\x23"} {
			for _, needle := range []string{"", "a", "aba", "aa", "\x00", "\xff", "日本", b, text, text + "!", "\x12"} {
				for _, p := range []int64{x, -1 << 63, 1<<63 - 1, -1, 0, 1, 2, 3, int64(len(text) - 1), int64(len(text)), int64(len(text) + 1)} {
					out.WriteString(stringPositionOracle(input, needle, p).String())
				}
			}
		}
		return out.String()
	}, false)
}

const stringSearchPositionOrder = `import cpp {Reset,Calls,Add} from "demo";
function Text(x:int64):string{return "ababa"+formatInteger(Add(uint64(x),Calls()))+"\0\xff";}
function Needle():string{return formatInteger(Add(Calls(),0));}
function Position():int64{return int64(Add(Calls(),0)%uint64(20))-2;}
function Evaluate(x:int64):string{
 Reset();const first=indexOf(Text(x),Needle(),Position());const c1=Calls();
 const last=lastIndexOf(Text(x),Needle(),Position());const c2=Calls();
 const has=includes(Text(x),Needle(),Position());const c3=Calls();
 const prefix=startsWith(Text(x),Needle(),Position());const c4=Calls();
 const suffix=endsWith(Text(x),Needle(),Position());const c5=Calls();
 const empty=indexOf("",Needle(),Position());
 return formatInteger(first)+","+formatInteger(c1)+","+formatInteger(last)+","+formatInteger(c2)+","+(has?"1":"0")+","+formatInteger(c3)+","+(prefix?"1":"0")+","+formatInteger(c4)+","+(suffix?"1":"0")+","+formatInteger(c5)+","+formatInteger(empty)+","+formatInteger(Calls());
}function result():int64{return len(Evaluate(5));}`

func TestCPPFrontendStringSearchPositionEvaluationOrder(t *testing.T) {
	checkTemplateOutput(t, stringSearchPositionOrder, func(x int64) string {
		count := uint64(0)
		add := func(a, b uint64) uint64 { count++; return a + b }
		text := func() string { return "ababa" + strconv.FormatUint(add(uint64(x), count), 10) + "\x00\xff" }
		needle := func() string { return strconv.FormatUint(add(count, 0), 10) }
		position := func() int64 { return int64(add(count, 0)%20) - 2 }
		results := make([]stringSearchResult, 5)
		counts := make([]uint64, 5)
		for i := range results {
			input, n, p := text(), needle(), position()
			results[i] = stringPositionOracle(input, n, p)
			counts[i] = count
		}
		n, p := needle(), position()
		empty := stringPositionOracle("", n, p).first
		flag := func(v bool) int {
			if v {
				return 1
			}
			return 0
		}
		return fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d,%d", results[0].first, counts[0], results[1].last, counts[1], flag(results[2].includes), counts[2], flag(results[3].prefix), counts[3], flag(results[4].suffix), counts[4], empty, count)
	}, true)
}

func stringSearchPositionConstantsSource() string {
	var source, checks strings.Builder
	for i, p := range []int64{-1 << 63, 1<<63 - 1, -1, 0, 1, 2, 3, 4, 5} {
		for j, needle := range []string{"", "aba", "a", "z"} {
			want := stringPositionOracle("ababa", needle, p)
			for k, method := range []string{"indexOf", "lastIndexOf", "includes", "startsWith", "endsWith"} {
				name := fmt.Sprintf("V%d_%d_%d", i, j, k)
				typ, value := "boolean", "false"
				switch k {
				case 0:
					typ, value = "int64", strconv.FormatInt(want.first, 10)
				case 1:
					typ, value = "int64", strconv.FormatInt(want.last, 10)
				case 2:
					value = strconv.FormatBool(want.includes)
				case 3:
					value = strconv.FormatBool(want.prefix)
				case 4:
					value = strconv.FormatBool(want.suffix)
				}
				fmt.Fprintf(&source, `const %s:%s=%s("ababa",%q,%d);`, name, typ, method, needle, p)
				fmt.Fprintf(&checks, `assert(%s==%s);assert(%s==%s("ababa",%q,%d));`, name, value, name, method, needle, p)
			}
		}
	}
	source.WriteString(`const SIZE:int64=indexOf("abcabc","a",1);function Evaluate(x:int64):int64{const bytes:[SIZE]uint8=[1,2,3];assert(len(bytes)==3);`)
	source.WriteString(checks.String())
	source.WriteString(`return x;}function result():int64{return Evaluate(5);}`)
	return source.String()
}

func TestCPPFrontendStringSearchPositionConstants(t *testing.T) {
	checkScalarLoopDifferential(t, stringSearchPositionConstantsSource(), func(x int64) int64 { return x })
}
