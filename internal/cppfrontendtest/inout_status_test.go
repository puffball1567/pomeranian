package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func inoutStatusScalarSource() string {
	var source strings.Builder
	source.WriteString(inoutStatusImports() + `function Evaluate(x:int64):string{let sum=uint64(0);for(let m=0;m<3;m++){const mode=int32(m);const code=m==0?int32(0):(m==1?int32(-17):int32(29));`)
	for _, shape := range inoutStatusShapes {
		prefixes := []string{shape.prefix}
		if shape.prefix == "P" || shape.prefix == "B" || shape.prefix == "U" {
			prefixes = append(prefixes, "c"+shape.prefix)
		}
		for _, width := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(width, "uint", "u"), "int", "i")
			for _, prefix := range prefixes {
				if !shape.array {
					fmt.Fprintf(&source, `{const input=%s(x);const changed=%s%s(input,%s(x+7),code,mode);assert(input==%s(x));assert(changed.status==code);assert(changed.value==(m==1?input:%s(x+7)));sum+=uint64(changed.status)+uint64(changed.value);}`, width, prefix, short, width, width, width)
				} else {
					fmt.Fprintf(&source, `{const input=[%s(x),%s(x+1),%s(x+2)];let changed=%s%s(input,%s(x+7),code,mode);const saved=changed;changed.value[0]=%s(0);changed.status=int32(99);assert(input==[%s(x),%s(x+1),%s(x+2)]);assert(saved.status==code);sum+=uint64(saved.status)+uint64(saved.value[0])*3+uint64(saved.value[1])*5+uint64(saved.value[2])*7;}`, width, width, width, prefix, short, width, width, width, width, width)
				}
			}
		}
		if shape.array {
			fmt.Fprintf(&source, `{const empty:[0]uint8=[];const e=%sSize0(empty,uint8(x+7),code,mode);assert(len(e.value)==0&&e.status==code);const original=repeat(uint8(x),4095);const large=%sSize4095(original,uint8(x+7),code,mode);assert(original[0]==uint8(x));sum+=uint64(e.status)+uint64(large.status);for(const value of large.value){sum+=uint64(value);}}`, shape.prefix, shape.prefix)
		}
	}
	for _, width := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		short := strings.ReplaceAll(strings.ReplaceAll(width, "uint", "u"), "int", "i")
		for _, prefix := range []string{"", "c"} {
			fmt.Fprintf(&source, `{const raw=%s(x);const r=%sCode%s(uint8(x),uint8(x+7),raw,mode);assert(r.status==raw);sum+=uint64(r.status)+uint64(r.value);}`, width, prefix, short)
		}
	}
	source.WriteString(`}return formatInteger(sum);}function result():int64{return len(Evaluate(5));}`)
	return source.String()
}

func inoutStatusScalarOracle(x int64) string {
	return inoutStatusScalarOracleWithCode(x, func(mode int) int32 { return []int32{0, -17, 29}[mode] })
}

func inoutStatusScalarOracleWithCode(x int64, codeAt func(int) int32) string {
	casts := []func(int64) uint64{func(v int64) uint64 { return uint64(int8(v)) }, func(v int64) uint64 { return uint64(int16(v)) }, func(v int64) uint64 { return uint64(int32(v)) }, func(v int64) uint64 { return uint64(v) }, func(v int64) uint64 { return uint64(uint8(v)) }, func(v int64) uint64 { return uint64(uint16(v)) }, func(v int64) uint64 { return uint64(uint32(v)) }, func(v int64) uint64 { return uint64(v) }}
	var sum uint64
	for mode := 0; mode < 3; mode++ {
		code := codeAt(mode)
		for _, shape := range inoutStatusShapes {
			repetitions := 1
			if shape.prefix == "P" || shape.prefix == "B" || shape.prefix == "U" {
				repetitions = 2
			}
			for r := 0; r < repetitions; r++ {
				for _, cast := range casts {
					if !shape.array {
						v := cast(x)
						if mode != 1 {
							v = cast(x + 7)
						}
						sum += uint64(code) + v
					} else {
						values := [3]uint64{cast(x), cast(x + 1), cast(x + 2)}
						if mode != 1 {
							values[0] = cast(x + 7)
						}
						if mode == 0 && shape.prefix != "U" {
							values[1], values[2] = cast(x+7), cast(x+7)
						}
						sum += uint64(code) + values[0]*3 + values[1]*5 + values[2]*7
					}
				}
			}
			if shape.array {
				sum += 2 * uint64(code)
				large := [4095]uint8{}
				for i := range large {
					large[i] = uint8(x)
				}
				if mode != 1 {
					large[0] = uint8(x + 7)
				}
				if mode == 0 && shape.prefix != "U" {
					for i := range large {
						large[i] = uint8(x + 7)
					}
				}
				for _, v := range large {
					sum += uint64(v)
				}
			}
		}
		for _, cast := range casts {
			v := uint64(uint8(x))
			if mode != 1 {
				v = uint64(uint8(x + 7))
			}
			sum += 2 * (cast(x) + v)
		}
	}
	return strconv.FormatUint(sum, 10)
}

func TestCPPFrontendInOutStatusDifferential(t *testing.T) {
	checkMutableNativeOutput(t, inoutStatusScalarSource(), inoutStatusBindings(), "testdata/inout_status.c", "testdata/inout_status.cpp", inoutStatusScalarOracle)
}

// Vary status independently of write mode: every mutation path must preserve
// zero, positive and negative codes without suppressing or reverting writes.
func TestCPPFrontendInOutStatusIndependentCodes(t *testing.T) {
	source := inoutStatusScalarSource()
	const correlated = "const code=m==0?int32(0):(m==1?int32(-17):int32(29));"
	if strings.Count(source, correlated) != 1 {
		t.Fatal("missing explicit status expression")
	}
	source = strings.Replace(source, correlated, "const code=int32(x);", 1)
	checkMutableNativeOutput(t, source, inoutStatusBindings(), "testdata/inout_status.c", "testdata/inout_status.cpp", func(x int64) string {
		return inoutStatusScalarOracleWithCode(x, func(int) int32 { return int32(x) })
	})
}

const inoutStatusOwnedSource = `function Seed(x:int64):[3]uint8{return [uint8(uint64(x)+Next()),uint8(Next()),uint8(Next())];}
function Read():[3]uint8{return [uint8(Next()),uint8(Next()),uint8(Next())];}
function Evaluate(x:int64):string{
 const word="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(x)+"\0\xff";
 let text="";
 for(let m=0;m<3;m++){
  const mode=int32(m);const code=m==0?int32(0):(m==1?int32(-17):int32(29));
  const scalar=RWord(word,word+"!",code,mode);assert(scalar.status==code);text+=formatInteger(scalar.status)+":"+scalar.value+"|";
  const input=[word,"tail",word+"?"];
  const a=AOwned0(input,word+"!",code,mode);const d=DOwned0(input,word+"!",code,mode);let f=FOwned0(input,word+"!",code,mode);
  assert(a==d&&d==f);const saved=f;f.status=int32(99);f.value[0]="changed";assert(input==[word,"tail",word+"?"]);assert(saved.status==code);
  text+=formatInteger(saved.status)+":"+saved.value[0]+"|"+saved.value[1]+"|"+saved.value[2]+"|"+f.value[0]+"|";
  const flags=[x<0,x==0,true];const db=DOwned1(flags,false,code,mode);const fb=FOwned1(flags,false,code,mode);assert(db==fb&&fb.status==code);assert(flags==[x<0,x==0,true]);
  text+=(db.value[0]?"1":"0")+(db.value[1]?"1":"0")+(db.value[2]?"1":"0")+"|";
  const rows=[[word,"a"],["b",word+"?"],["c","d"]];const dr=DOwned2(rows,[word+"!","new"],code,mode);let fr=FOwned2(rows,[word+"!","new"],code,mode);assert(dr==fr&&dr.status==code);const keep=fr;fr.value[0][0]="modified";assert(rows[0][0]==word);
  text+=keep.value[0][0]+"|"+keep.value[0][1]+"|"+keep.value[1][0]+"|"+keep.value[1][1]+"|"+keep.value[2][0]+"|"+keep.value[2][1]+"|";
 }
 Reset();const changed=Ordered(Seed(x),Read(),Next());const c1=Calls();Ordered(Seed(x),Read(),Next());const c2=Calls();
 const empty:[0]uint8=[];const e=DSize0(empty,uint8(0),int32(-17),int32(2));FSize0(empty,uint8(0),int32(29),int32(0));const c3=Calls();assert(e.status==int32(-17)&&len(e.value)==0);
 const original=[uint8(x),uint8(2),uint8(3)];const alias=Ordered(original,original,7);assert(original[0]==uint8(x));assert(alias.status==uint64(7));
 return text+formatInteger(changed.status)+":"+formatInteger(changed.value[0])+","+formatInteger(changed.value[1])+","+formatInteger(changed.value[2])+":"+formatInteger(c1)+","+formatInteger(c2)+","+formatInteger(c3)+":"+formatInteger(alias.value[0])+","+formatInteger(alias.value[2]);
}function result():int64{return len(Evaluate(5));}`

func inoutStatusOwnedOracle(x int64) string {
	word := strings.Repeat("0123456789abcdef", 4) + strconv.FormatInt(x, 10) + "\x00\xff"
	var text strings.Builder
	for mode := 0; mode < 3; mode++ {
		code := []int32{0, -17, 29}[mode]
		scalar := word
		if mode != 1 {
			scalar = word + "!"
		}
		fmt.Fprintf(&text, "%d:%s|", code, scalar)
		values := [3]string{word, "tail", word + "?"}
		if mode != 1 {
			values[0] = word + "!"
		}
		if mode == 0 {
			values[1], values[2] = word+"!", word+"!"
		}
		fmt.Fprintf(&text, "%d:%s|%s|%s|changed|", code, values[0], values[1], values[2])
		flags := [3]bool{x < 0, x == 0, true}
		if mode != 1 {
			flags[0] = false
		}
		if mode == 0 {
			flags[1], flags[2] = false, false
		}
		for _, flag := range flags {
			if flag {
				text.WriteByte('1')
			} else {
				text.WriteByte('0')
			}
		}
		text.WriteByte('|')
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
	var count uint64
	next := func() uint64 { count++; return count }
	seed := func() [3]uint8 {
		a := uint8(uint64(x) + next())
		b := uint8(next())
		c := uint8(next())
		return [3]uint8{a, b, c}
	}
	read := func() [3]uint8 { a := uint8(next()); b := uint8(next()); c := uint8(next()); return [3]uint8{a, b, c} }
	ordered := func(a, input [3]uint8, code uint64) [3]uint8 {
		count++
		a[0] = uint8(uint64(input[0]) + code)
		a[2] = input[0]
		return a
	}
	a, input := seed(), read()
	code := next()
	changed := ordered(a, input, code)
	c1 := count
	a, input = seed(), read()
	unused := next()
	ordered(a, input, unused)
	c2 := count
	count += 2
	c3 := count
	original := [3]uint8{uint8(x), 2, 3}
	alias := ordered(original, original, 7)
	fmt.Fprintf(&text, "%d:%d,%d,%d:%d,%d,%d:%d,%d", code, changed[0], changed[1], changed[2], c1, c2, c3, alias[0], alias[2])
	return text.String()
}

func TestCPPFrontendInOutStatusOwningAndOrder(t *testing.T) {
	checkMutableNativeOutput(t, inoutStatusImports()+inoutStatusOwnedSource, inoutStatusBindings(), "testdata/inout_status.c", "testdata/inout_status.cpp", inoutStatusOwnedOracle)
}

func TestCPPFrontendInOutStatusCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, inoutStatusBindings()), inoutStatusImports()+inoutStatusOwnedSource)
}
