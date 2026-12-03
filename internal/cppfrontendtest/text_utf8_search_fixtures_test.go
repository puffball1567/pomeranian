package cppfrontendtest

import (
	"strings"
	"unicode/utf8"
)

const utf8SearchResult = "{firstOK:boolean,first:int64,lastOK:boolean,last:int64}"

func utf8SearchFiles() map[string]string {
	return map[string]string{
		"main.kirsrc": `import {SearchReference} from "./reference.kirsrc";
function MethodCase(value:string,needle:string):` + utf8SearchResult + ` {
  const first=value.indexOfUtf8(needle);
  const last=value["lastIndexOfUtf8"](needle);
  return {firstOK:first.ok,first:first.value,lastOK:last.ok,last:last.value};
}
function ReferenceCase(value:string,needle:string):` + utf8SearchResult + ` {
  return SearchReference(value,needle);
}
function result():int64 {return 42;}
`,
		"reference.kirsrc": `import {indexOfUtf8 as first,lastIndexOfUtf8 as last} from "std/text";
export function SearchReference(value:string,needle:string):` + utf8SearchResult + ` {
  const locate:(value:string,needle:string)=>{ok:boolean,value:int64}=first;
  const f=locate(value,needle);
  const l=last(value,needle);
  return {firstOK:f.ok,first:f.value,lastOK:l.ok,last:l.value};
}
`,
	}
}

type utf8SearchCase struct {
	value, needle string
}

func utf8SearchCases() []utf8SearchCase {
	var rows []utf8SearchCase
	for first := range 256 {
		for second := range 256 {
			value := string([]byte{byte(first), byte(second)})
			rows = append(rows,
				utf8SearchCase{value, ""},
				utf8SearchCase{value, value[:1]},
				utf8SearchCase{value, value},
			)
		}
	}
	for _, text := range []string{
		"", "abc", "A¢€🐱\x00�\ufeff\uffff", "🐱🐱🐱", "aaaa", "é e\u0301",
		"A🐱A🐱", "A🐱\xff", "A🐱\xf0\x90", "\xef\xbf\xbd",
	} {
		for _, needle := range []string{
			"", "a", "A", "¢", "€", "🐱", "🐱🐱", "🐱A", "A🐱", "\x00",
			"�", "\ufeff", "\uffff", "é", "e\u0301", "aa", "abc", "missing",
			"\xff", "\x80", "\xc0\x80", "\xed\xa0\x80", "\xf4\x90\x80\x80",
		} {
			rows = append(rows, utf8SearchCase{text, needle})
		}
	}
	for _, row := range utf8TextCases()[65536:] {
		rows = append(rows, utf8SearchCase{"A🐱" + row.text, "🐱"})
	}
	long := strings.Repeat("a¢€🐱", 16384)
	return append(rows,
		utf8SearchCase{long, "€🐱a"},
		utf8SearchCase{long, ""},
		utf8SearchCase{long + "\xff", "a"},
	)
}

func goUTF8Search(row utf8SearchCase) (ok bool, first, last int64) {
	if !utf8.ValidString(row.value) || !utf8.ValidString(row.needle) {
		return false, 0, 0
	}
	scalarIndex := func(offset int) int64 {
		if offset < 0 {
			return -1
		}
		return int64(utf8.RuneCountInString(row.value[:offset]))
	}
	return true, scalarIndex(strings.Index(row.value, row.needle)),
		scalarIndex(strings.LastIndex(row.value, row.needle))
}

const utf8SearchEffects = `
function Mark(n:int64):int64{return n;}
function Reset():void{}
function Trace():uint64{return 0;}
function Text():string{Mark(1);return "A🐱B🐱";}
function Needle():string{Mark(2);return "🐱";}
function Observe():[3]uint64{
  Reset();
  const first=Text().indexOfUtf8(Needle());
  const last=Text().lastIndexOfUtf8(Needle());
  Text().lastIndexOfUtf8(Needle());
  return [Trace(),uint64(first.value),uint64(last.value)];
}
function result():int64{return 42;}
`
