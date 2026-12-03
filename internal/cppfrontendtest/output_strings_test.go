package cppfrontendtest

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func outputStringsSource() string {
	var source strings.Builder
	source.WriteString(outputStringImports() + booleanFormatSource + `function Evaluate(x:int64):string{const input="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(x)+"\0\xff";let text="";for(let m=0;m<3;m++){const mode=int32(m);const expected=m==0?input+"\0\xff!":(m==2?input:"");const copy=m==0?input+":copy":"";const ready=m==0;const flags=[ready,ready,m!=1];`)
	for _, width := range []string{"void", "boolean", "int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"} {
		short := strings.ReplaceAll(strings.ReplaceAll(width, "uint", "u"), "int", "i")
		if width == "boolean" {
			short = "bool"
		}
		call, value, status := "Read"+short+`3(input,mode)`, "r", ""
		if width != "void" {
			code := width + "(x)"
			if width == "boolean" {
				code = "x%2==0"
			}
			call = "Read" + short + `3(input,` + code + `,mode)`
			value, status = "r.value", "formatInteger(r.status)"
			if width == "boolean" {
				status = "Flag(r.status)"
			}
		}
		fmt.Fprintf(&source, `{let r=%s;const saved=r;assert(%s.text==expected&&%s.copy==copy&&%s.ready==ready&&%s.flags==flags&&%s.written==uint32(len(expected)));`, call, value, value, value, value, value)
		if width != "void" {
			code := width + "(x)"
			if width == "boolean" {
				code = "x%2==0"
			}
			fmt.Fprintf(&source, `assert(r.status==(%s));text+=%s+":";`, code, status)
		}
		fmt.Fprintf(&source, `text+=%s.text+"|"+%s.copy+"|"+Flag(%s.ready)+Bits(%s.flags)+formatInteger(%s.written)+"|";%s.text="changed";%s.copy+="changed";%s.flags[0]=!%s.flags[0];`, value, value, value, value, value, value, value, value, value)
		saved := "saved"
		if width != "void" {
			saved += ".value"
		}
		fmt.Fprintf(&source, `assert(%s.text==expected&&%s.copy==copy&&%s.flags==flags);}`, saved, saved, saved)
	}
	source.WriteString(`const empty=Readbool0(input,false,mode);assert(empty.status==false&&len(empty.value.flags)==0&&empty.value.text==expected);const large=Readbool4091(input,false,mode);assert(large.status==false&&large.value.text==expected&&large.value.flags[0]==ready&&large.value.flags[4090]==(m!=1));const plain=Readvoid4091(input,mode);assert(plain.text==expected&&plain.flags[4090]==(m!=1));text+=empty.value.text+"|"+Flag(large.value.flags[0])+Flag(large.value.flags[4090])+"|";}
Reset();const ordered=Readbool3(formatInteger(Next()),Next()%2==0,int32(Next()%3));assert(Calls()==uint64(4)&&ordered.status==true&&ordered.value.text=="1\0\xff!"&&ordered.value.copy=="1:copy");Readbool0(input,false,int32(1));assert(Calls()==uint64(5));assert(input=="0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"+formatInteger(x)+"\0\xff");return text+ordered.value.text+"|"+ordered.value.copy+"|"+formatInteger(Calls());}function result():int64{return len(Evaluate(5));}`)
	return source.String()
}

func outputStringsOracle(x int64) string {
	input := strings.Repeat("0123456789abcdef", 4) + strconv.FormatInt(x, 10) + "\x00\xff"
	var text strings.Builder
	for mode := 0; mode < 3; mode++ {
		value, copy := "", ""
		if mode == 0 {
			value, copy = input+"\x00\xff!", input+":copy"
		} else if mode == 2 {
			value = input
		}
		flags := [3]bool{mode == 0, mode == 0, mode != 1}
		statuses := []string{"", boolFlag(x%2 == 0), fmt.Sprint(int8(x)), fmt.Sprint(int16(x)), fmt.Sprint(int32(x)), fmt.Sprint(x), fmt.Sprint(uint8(x)), fmt.Sprint(uint16(x)), fmt.Sprint(uint32(x)), fmt.Sprint(uint64(x))}
		for i, status := range statuses {
			if i != 0 {
				text.WriteString(status + ":")
			}
			fmt.Fprintf(&text, "%s|%s|%s%s%d|", value, copy, boolFlag(mode == 0), boolBits(flags), len(value))
		}
		text.WriteString(value + "|" + boolFlag(mode == 0) + boolFlag(mode != 1) + "|")
	}
	return text.String() + "1\x00\xff!|1:copy|5"
}

func TestCPPFrontendOutputStringsDifferential(t *testing.T) {
	checkMutableNativeOutput(t, outputStringsSource(), outputStringBindings(), "testdata/inout_status.c", "testdata/out_string.cpp", outputStringsOracle)
}

func TestCPPFrontendOutputStringsCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, writeOutCatalog(t, outputStringBindings()), outputStringsSource())
}
