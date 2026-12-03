package cppfrontendtest

import (
	"math"
	"strings"
	"unicode/utf8"
)

const utf8SplitRecord = "{ok:boolean,value:Array<string>}"
const utf8SplitPair = "{all:" + utf8SplitRecord + ",limited:" + utf8SplitRecord + "}"

func utf8SplitFiles() map[string]string {
	return map[string]string{
		"main.kirsrc": `import {SplitReference} from "./reference.kirsrc";
function MethodCase(value:string,separator:string,limit:int64):` + utf8SplitPair + ` {
  return {all:value.splitUtf8(separator),limited:value["splitNUtf8"](separator,limit)};
}
function ReferenceCase(value:string,separator:string,limit:int64):` + utf8SplitPair + ` {
  return SplitReference(value,separator,limit);
}
function result():int64 {return 42;}`,
		"reference.kirsrc": `import {splitUtf8,splitNUtf8 as split} from "std/text";
export function SplitReference(value:string,separator:string,limit:int64):` + utf8SplitPair + ` {
  const bounded:(value:string,separator:string,limit:int64)=>` + utf8SplitRecord + `=split;
  return {all:splitUtf8(value,separator),limited:bounded(value,separator,limit)};
}
`,
	}
}

type utf8SplitCase struct {
	text, separator string
	limit           int64
}

func utf8SplitCases() []utf8SplitCase {
	var rows []utf8SplitCase
	for first := range 256 {
		for second := range 256 {
			text := string([]byte{byte(first), byte(second)})
			rows = append(rows, utf8SplitCase{text, "", int64(second % 4)})
		}
	}
	limits := []int64{math.MinInt64, -1, 0, 1, 2, 3, 6, math.MaxInt64}
	for _, text := range []string{
		"", "abc", "aaaaa", "猫猫猫", "🐱\x00🐱", "¢€🐱é e\u0301", "🐱a🐱🐱a🐱", "A🐱\xff", "猫\xe8\x80",
	} {
		for _, sep := range []string{"", "a", "aa", "猫", "猫猫", "🐱", "a🐱", "\x00", "é", "e\u0301", "missing", "\xff", "\xa6"} {
			for _, limit := range limits {
				rows = append(rows, utf8SplitCase{text, sep, limit})
			}
		}
	}
	for _, row := range utf8TextCases()[65536:] {
		rows = append(rows,
			utf8SplitCase{"A🐱" + row.text, "🐱", 1},
			utf8SplitCase{"A🐱B", row.text, 0})
	}
	long := strings.Repeat("¢🐱", 4096)
	return append(rows,
		utf8SplitCase{long, "", 2},
		utf8SplitCase{long, "🐱", math.MaxInt64},
		utf8SplitCase{long + "\xff", "🐱", 0},
	)
}

func goUTF8Split(row utf8SplitCase) (ok bool, all, limited []string) {
	if !utf8.ValidString(row.text) || !utf8.ValidString(row.separator) {
		return false, nil, nil
	}
	limit := row.limit
	if limit < 0 || limit > int64(len(row.text))+1 {
		limit = -1
	}
	return true, strings.Split(row.text, row.separator), strings.SplitN(row.text, row.separator, int(limit))
}

const utf8SplitEffects = `
function Mark(n:int64):int64{return n;}
function Reset():void{}
function Trace():uint64{return 0;}
function Text():string{Mark(1);return "A🐱B";}
function Separator():string{Mark(2);return "";}
function Limit():int64{Mark(3);return 2;}
function Observe():[3]uint64{
  Reset();
  const fields=Text().splitNUtf8(Separator(),Limit());
  Text().splitNUtf8(Separator(),Limit());
  const last=arrayRead(fields.value,1);
  if(!fields.ok||!last.ok){return [Trace(),0,0];}
  return [Trace(),uint64(fields.value.length),uint64(last.value.length)];
}
function result():int64{return 42;}
`
