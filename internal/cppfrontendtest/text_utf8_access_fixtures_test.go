package cppfrontendtest

import (
	"math"
	"strings"
	"unicode/utf8"
)

const utf8HexReaderCPP = `
static std::string ReadText(const std::string& hex) {
  std::string result;
  int high = -1;
  bool prefix = true;
  for (unsigned char c : hex) {
    if (prefix) {
      prefix = false;
      continue;
    }
    const int digit = c >= '0' && c <= '9' ? c - '0' : c - 'a' + 10;
    if (high < 0) high = digit;
    else {
      result.push_back(static_cast<char>(high * 16 + digit));
      high = -1;
    }
  }
  return result;
}
`

const utf8AccessResult = "{atOK:boolean,point:uint32,sliceOK:boolean,text:string}"

func utf8AccessFiles() map[string]string {
	return map[string]string{
		"main.kirsrc": `import {AccessReference} from "./reference.kirsrc";
function MethodCase(text:string,index:int64,start:int64,end:int64):` + utf8AccessResult + ` {
  const at=text.utf8CodePointAt(index);
  const part=text["sliceUtf8CodePoints"](start,end);
  return {atOK:at.ok,point:at.value,sliceOK:part.ok,text:part.value};
}
function ReferenceCase(text:string,index:int64,start:int64,end:int64):` + utf8AccessResult + ` {
  return AccessReference(text,index,start,end);
}
function result():int64 {return 42;}
`,
		"reference.kirsrc": `import {utf8CodePointAt as at,sliceUtf8CodePoints as slicePoints} from "std/text";
export function AccessReference(text:string,index:int64,start:int64,end:int64):` + utf8AccessResult + ` {
  const getter:(value:string,index:int64)=>{ok:boolean,value:uint32}=at;
  const cutter:(value:string,start:int64,end:int64)=>{ok:boolean,value:string}=slicePoints;
  const point=getter(text,index);
  const part=cutter(text,start,end);
  return {atOK:point.ok,point:point.value,sliceOK:part.ok,text:part.value};
}
`,
	}
}

type utf8AccessCase struct {
	text              string
	index, start, end int64
}

func utf8AccessCases() []utf8AccessCase {
	var rows []utf8AccessCase
	for _, row := range utf8TextCases() {
		rows = append(rows, utf8AccessCase{row.text, 0, 0, 1}, utf8AccessCase{row.text, 1, 1, 2})
	}
	for _, value := range []string{"", "\x00", "A¢€🐱\x00�\ufeff\uffff", "A🐱\xff", "A🐱\xf0\x90"} {
		positions := []int64{math.MinInt64, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, math.MaxInt64}
		for _, start := range positions {
			for _, end := range positions {
				rows = append(rows, utf8AccessCase{value, start, start, end})
			}
		}
	}
	long := strings.Repeat("a¢€🐱", 16384)
	return append(rows,
		utf8AccessCase{long, 65535, 65532, 65536},
		utf8AccessCase{long, 65536, 65536, 65536},
		utf8AccessCase{long, 0, 0, 65536},
		utf8AccessCase{long + "\xff", 0, 0, 65536},
	)
}

func goUTF8Access(row utf8AccessCase) (bool, uint32, bool, string) {
	if !utf8.ValidString(row.text) {
		return false, 0, false, ""
	}
	points := []rune(row.text)
	count := int64(len(points))
	atOK := row.index >= 0 && row.index < count
	var point uint32
	if atOK {
		point = uint32(points[row.index])
	}
	sliceOK := row.start >= 0 && row.end >= row.start && row.end <= count
	var part string
	if sliceOK {
		part = string(points[row.start:row.end])
	}
	return atOK, point, sliceOK, part
}

const utf8AccessEffects = `
function Mark(n:int64):int64{return n;}
function Reset():void{}
function Trace():uint64{return 0;}
function Text():string{Mark(1);return "A🐱";}
function Start():int64{Mark(2);return 0;}
function End():int64{Mark(3);return 2;}
function Index():int64{Mark(4);return 1;}
function Observe():[5]uint64{
  Reset();
  const part=Text().sliceUtf8CodePoints(Start(),End());
  const point=Text().utf8CodePointAt(Index());
  Text().sliceUtf8CodePoints(Start(),End());
  return [Trace(),part.ok?uint64(1):uint64(0),uint64(part.value.length),
          point.ok?uint64(1):uint64(0),uint64(point.value)];
}
function result():int64{return 42;}
`
