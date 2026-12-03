package cppfrontendtest

import (
	"fmt"
	"strings"
)

const textBuildersImports = `import {join,toLowerAscii,toUpperAscii,split} from "std/text";`

const textBuildersSource = textBuildersImports + `
function TextBuild(value:string,separator:string):{joined:string,defaultJoined:string,marked:string,lower:string,upper:string,cycled:string,empty:string,single:string,source:string}{
 const parts=split(value,separator);const original=value;const before=parts;
 const joined=join(parts,separator);const defaultJoined=join(parts);const marked=join(parts,"|\0");
 const changed=arrayWrite(parts,0,"changed").value;
 return {joined:joined,defaultJoined:defaultJoined,marked:marked,lower:toLowerAscii(value),upper:toUpperAscii(value),
 cycled:toLowerAscii(toUpperAscii(value)),empty:join([]),single:join([value],separator),source:original};
}
function result():int64{return len(join(["a","b"],","));}`

var textBuilderFields = []string{"joined", "defaultJoined", "marked", "lower", "upper", "cycled", "empty", "single", "source"}

const stringBuilderSource = `function Mark(n:int64):int64{return n;}function Reset():void{}function Trace():uint64{return 0;}
function Effect(value:string):string{Mark(7);return value+"!";}
function Builders(value:string,suffix:string):{original:string,fast:string,self:string,sliced:string,called:string,loop:string,inner:string,final:string,trace:uint64}{
 Reset();let text=value;const original=text;text+=suffix;const fast=text;
 text+=text;const self=text;text+=slice(text,0,len(text));const sliced=text;text+=Effect(suffix);const called=text;
 let loop="";for(let i=0;i<5;i+=1){loop+=suffix;}
 let inner="";{let text="inner";text+=suffix;inner=text;}
 text=original+suffix;
 return {original:original,fast:fast,self:self,sliced:sliced,called:called,loop:loop,inner:inner,final:text,trace:Trace()};
}
function result():int64{return len(Builders("a","b").called);}`

func asciiTextCase(value string, upper bool) string {
	data := []byte(value)
	for i, b := range data {
		if upper && b >= 'a' && b <= 'z' {
			data[i] = b - ('a' - 'A')
		} else if !upper && b >= 'A' && b <= 'Z' {
			data[i] = b + ('a' - 'A')
		}
	}
	return string(data)
}

func textBuilderExpected(row standardTextInput) string {
	parts := handwrittenTextSplit(row.value, row.separator, -1)
	values := []string{strings.Join(parts, row.separator), strings.Join(parts, ""), strings.Join(parts, "|\x00"), asciiTextCase(row.value, false), asciiTextCase(row.value, true), asciiTextCase(asciiTextCase(row.value, true), false), "", row.value, row.value}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	out.WriteByte('\n')
	return out.String()
}

func builderInputs() []standardTextInput {
	rows := standardTextInputs()
	for _, v := range []string{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz", "İıßΣσ🐱\x00\xffAZaz", strings.Repeat("aB\x00🐱", 128)} {
		rows = append(rows, standardTextInput{v, ",", 0})
	}
	return rows
}

const textBuilderHexCPP = `
static unsigned HexDigit(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
static std::string InputHex(const std::string& token){std::string out;for(std::size_t i=1;i+1<token.size();i+=2)out.push_back(static_cast<char>(HexDigit(token[i])*16+HexDigit(token[i+1])));return out;}
`
