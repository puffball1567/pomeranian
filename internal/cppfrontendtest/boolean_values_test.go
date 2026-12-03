package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const booleanFormatSource = `function Flag(v:boolean):string{return v?"1":"0";}function Bits(v:[3]boolean):string{return Flag(v[0])+Flag(v[1])+Flag(v[2]);}`

func booleanValuesSource() string {
	var source strings.Builder
	source.WriteString(booleanImports() + booleanFormatSource + `function Evaluate(x:int64):string{const input=x<0;const replacement=x%2==0;const original=[input,true,x==0];let text="";let sum=uint64(0);for(let m=0;m<3;m++){const mode=int32(m);const integer=m==0?int32(0):(m==1?int32(-17):int32(29));for(let c=0;c<2;c++){const code=c!=0;`)
	for _, shape := range inoutStatusShapes {
		if !shape.array {
			fmt.Fprintf(&source, `{const expected=m==1?input:replacement;const plain=%sPlain(input,replacement,mode);const r=%sBool(input,replacement,code,mode);const i=%sInteger(input,replacement,integer,mode);assert(plain==expected&&r.value==expected&&i.value==expected&&r.status==code&&i.status==integer);text+=Flag(plain)+Flag(r.status)+Flag(r.value)+formatInteger(i.status)+Flag(i.value)+"|";}`, shape.prefix, shape.prefix, shape.prefix)
		} else {
			full := "m==0"
			if shape.prefix == "U" {
				full = "false"
			}
			fmt.Fprintf(&source, `{const expected=[m==1?input:replacement,%s?replacement:true,%s?replacement:x==0];const plain=%sPlain(original,replacement,mode);let r=%sBool(original,replacement,code,mode);const i=%sInteger(original,replacement,integer,mode);assert(plain==expected&&r.value==expected&&i.value==expected&&r.status==code&&i.status==integer);const saved=r;r.value[0]=!r.value[0];r.status=!r.status;assert(saved.value==expected&&saved.status==code&&original==[input,true,x==0]);text+=Bits(plain)+Flag(saved.status)+Bits(saved.value)+formatInteger(i.status)+Bits(i.value)+"|";}`, full, full, shape.prefix, shape.prefix, shape.prefix)
		}
		for _, width := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(width, "uint", "u"), "int", "i")
			if !shape.array {
				fmt.Fprintf(&source, `{const r=%s%s(%s(x),%s(x+7),code,mode);assert(r.status==code&&r.value==(m==1?%s(x):%s(x+7)));sum+=uint64(r.value);}`, shape.prefix, short, width, width, width, width)
			} else {
				full := "m==0"
				if shape.prefix == "U" {
					full = "false"
				}
				fmt.Fprintf(&source, `{const r=%s%s([%s(x),%s(x+1),%s(x+2)],%s(x+7),code,mode);assert(r.status==code&&r.value==[m==1?%s(x):%s(x+7),%s?%s(x+7):%s(x+1),%s?%s(x+7):%s(x+2)]);sum+=uint64(r.value[0])*3+uint64(r.value[1])*5+uint64(r.value[2])*7;}`, shape.prefix, short, width, width, width, width, width, width, full, width, width, full, width, width)
			}
		}
	}
	for _, prefix := range []string{"V", "O"} {
		if prefix == "V" {
			source.WriteString(`{const expected=m==1?false:replacement;const plain=VPlain(replacement,mode);const r=Vbool(replacement,code,mode);const i=VInteger(replacement,integer,mode);assert(plain==expected&&r.value==expected&&i.value==expected&&r.status==code&&i.status==integer);text+=Flag(plain)+Flag(r.status)+Flag(r.value)+formatInteger(i.status)+Flag(i.value)+"|";}`)
		} else {
			source.WriteString(`{const expected=[m==0?replacement:false,m==0?replacement:false,m==1?false:replacement];const plain=OPlain(replacement,mode);const r=Obool(replacement,code,mode);const i=OInteger(replacement,integer,mode);assert(plain==expected&&r.value==expected&&i.value==expected&&r.status==code&&i.status==integer);text+=Bits(plain)+Flag(r.status)+Bits(r.value)+formatInteger(i.status)+Bits(i.value)+"|";}`)
		}
		for _, width := range []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
			short := strings.ReplaceAll(strings.ReplaceAll(width, "uint", "u"), "int", "i")
			if prefix == "V" {
				fmt.Fprintf(&source, `{const r=V%s(%s(x),code,mode);assert(r.status==code&&r.value==(m==1?%s(0):%s(x)));sum+=uint64(r.value);}`, short, width, width, width)
			} else {
				fmt.Fprintf(&source, `{const r=O%s(%s(x),code,mode);assert(r.status==code&&r.value==[m==0?%s(x):%s(0),m==0?%s(x):%s(0),m==1?%s(0):%s(x)]);sum+=uint64(r.value[0])*3+uint64(r.value[1])*5+uint64(r.value[2])*7;}`, short, width, width, width, width, width, width, width)
			}
		}
	}
	source.WriteString(`const plain=Fields(replacement,mode);const tagged=FieldsStatus(replacement,code,mode);const expectedMask=[m==0?replacement:false,m==0?replacement:false,m==1?false:replacement];const ready=m==0?replacement:false;const tag=m==0?uint8(13):(m==1?uint8(0):uint8(29));assert(plain.mask==expectedMask&&plain.ready==ready&&plain.tag==tag&&tagged.status==code&&tagged.value==plain);text+=Flag(tagged.status)+Bits(tagged.value.mask)+Flag(tagged.value.ready)+formatInteger(tagged.value.tag)+"|";}}`)
	for _, shape := range inoutStatusShapes {
		if shape.array {
			fmt.Fprintf(&source, `{const empty:[0]boolean=[];const e=%sSize0(empty,replacement,false,int32(2));assert(e.status==false&&len(e.value)==0);const values=repeat(input,4095);const changed=%sSize4095(values,replacement,false,int32(2));assert(changed.status==false&&changed.value[0]==replacement&&changed.value[1]==input&&changed.value[4094]==input&&values[0]==input);const max=%sMax(repeat(input,4096),replacement,int32(0));`, shape.prefix, shape.prefix, shape.prefix)
			if shape.prefix == "U" {
				source.WriteString(`assert(max[0]==replacement&&max[4095]==input);`)
			} else {
				source.WriteString(`assert(max[0]==replacement&&max[4095]==replacement);`)
			}
			source.WriteString(`text+=Flag(changed.status)+Flag(changed.value[0])+Flag(changed.value[4094])+Flag(max[4095])+"|";}`)
		}
	}
	source.WriteString(`const empty=OSize0(replacement,false,int32(2));assert(empty.status==false&&len(empty.value)==0);const large=OSize4095(replacement,false,int32(2));assert(large.status==false&&large.value[0]==false&&large.value[4094]==replacement);const max=OMax(replacement,int32(0));assert(max[0]==replacement&&max[4095]==replacement);return text+formatInteger(sum)+"|"+Flag(large.value[4094])+Flag(max[4095]);}function result():int64{return len(Evaluate(5));}`)
	return source.String()
}

func boolFlag(v bool) string {
	if v {
		return "1"
	}
	return "0"
}
func boolBits(v [3]bool) string { return boolFlag(v[0]) + boolFlag(v[1]) + boolFlag(v[2]) }

func booleanValuesOracle(x int64) string {
	input, replacement := x < 0, x%2 == 0
	var text strings.Builder
	var sum uint64
	casts := []func(int64) uint64{func(v int64) uint64 { return uint64(int8(v)) }, func(v int64) uint64 { return uint64(int16(v)) }, func(v int64) uint64 { return uint64(int32(v)) }, func(v int64) uint64 { return uint64(v) }, func(v int64) uint64 { return uint64(uint8(v)) }, func(v int64) uint64 { return uint64(uint16(v)) }, func(v int64) uint64 { return uint64(uint32(v)) }, func(v int64) uint64 { return uint64(v) }}
	for mode := 0; mode < 3; mode++ {
		integer := []int32{0, -17, 29}[mode]
		for c := 0; c < 2; c++ {
			code := c != 0
			for _, shape := range inoutStatusShapes {
				value := input
				if mode != 1 {
					value = replacement
				}
				bits := boolFlag(value)
				if shape.array {
					values := [3]bool{input, true, x == 0}
					if mode != 1 {
						values[0] = replacement
					}
					if mode == 0 && shape.prefix != "U" {
						values[1], values[2] = replacement, replacement
					}
					bits = boolBits(values)
				}
				text.WriteString(bits + boolFlag(code) + bits + fmt.Sprint(integer) + bits + "|")
				for _, cast := range casts {
					if !shape.array {
						v := cast(x)
						if mode != 1 {
							v = cast(x + 7)
						}
						sum += v
					} else {
						a := [3]uint64{cast(x), cast(x + 1), cast(x + 2)}
						if mode != 1 {
							a[0] = cast(x + 7)
						}
						if mode == 0 && shape.prefix != "U" {
							a[1], a[2] = cast(x+7), cast(x+7)
						}
						sum += a[0]*3 + a[1]*5 + a[2]*7
					}
				}
			}
			value := mode != 1 && replacement
			bits := boolFlag(value)
			text.WriteString(bits + boolFlag(code) + bits + fmt.Sprint(integer) + bits + "|")
			array := [3]bool{mode == 0 && replacement, mode == 0 && replacement, mode != 1 && replacement}
			bits = boolBits(array)
			text.WriteString(bits + boolFlag(code) + bits + fmt.Sprint(integer) + bits + "|")
			for _, cast := range casts {
				v := uint64(0)
				if mode != 1 {
					v = cast(x)
				}
				sum += v
				a := [3]uint64{}
				if mode == 0 {
					a = [3]uint64{cast(x), cast(x), cast(x)}
				} else if mode == 2 {
					a[2] = cast(x)
				}
				sum += a[0]*3 + a[1]*5 + a[2]*7
			}
			tag := []uint8{13, 0, 29}[mode]
			text.WriteString(boolFlag(code) + boolBits(array) + boolFlag(mode == 0 && replacement) + fmt.Sprint(tag) + "|")
		}
	}
	for _, shape := range inoutStatusShapes {
		if shape.array {
			last := replacement
			if shape.prefix == "U" {
				last = input
			}
			text.WriteString("0" + boolFlag(replacement) + boolFlag(input) + boolFlag(last) + "|")
		}
	}
	return text.String() + strconv.FormatUint(sum, 10) + "|" + boolFlag(replacement) + boolFlag(replacement)
}

func TestCPPFrontendBooleanValues(t *testing.T) {
	checkMutableNativeOutput(t, booleanValuesSource(), booleanBindings(), "testdata/inout_status.c", "testdata/boolean_api.cpp", booleanValuesOracle)
}
