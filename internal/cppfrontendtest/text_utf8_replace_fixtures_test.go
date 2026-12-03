package cppfrontendtest

import (
	"strings"
	"unicode/utf8"
)

const utf8ReplaceRecord = "{ok:boolean,value:string}"
const utf8ReplacePair = "{first:" + utf8ReplaceRecord + ",all:" + utf8ReplaceRecord + "}"

func utf8ReplaceFiles() map[string]string {
	return map[string]string{
		"main.kirsrc": `import {ReplaceReference} from "./reference.kirsrc";
function MethodCase(value:string,needle:string,replacement:string):` + utf8ReplacePair + ` {
  return {first:value.replaceUtf8(needle,replacement),all:value["replaceAllUtf8"](needle,replacement)};
}
function ReferenceCase(value:string,needle:string,replacement:string):` + utf8ReplacePair + ` {
  return ReplaceReference(value,needle,replacement);
}
function result():int64{return 42;}`,
		"reference.kirsrc": `import {replaceUtf8,replaceAllUtf8 as replaceAll} from "std/text";
export function ReplaceReference(value:string,needle:string,replacement:string):` + utf8ReplacePair + ` {
  const first:(value:string,needle:string,replacement:string)=>` + utf8ReplaceRecord + `=replaceUtf8;
  return {first:first(value,needle,replacement),all:replaceAll(value,needle,replacement)};
}`,
	}
}

type utf8ReplaceCase struct {
	text, needle, replacement string
}

func utf8ReplaceCases() []utf8ReplaceCase {
	var rows []utf8ReplaceCase
	for first := range 256 {
		for second := range 256 {
			text := string([]byte{byte(first), byte(second)})
			rows = append(rows,
				utf8ReplaceCase{text, "", "猫"},
				utf8ReplaceCase{"A🐱B", text, "$&"},
				utf8ReplaceCase{"A🐱B", "missing", text},
			)
		}
	}
	for _, text := range []string{"", "abc", "aaaaa", "猫猫猫", "A🐱B🐱", "é e\u0301", "A\x00🐱", "A🐱\xff"} {
		for _, needle := range []string{"", "a", "aa", "猫", "猫猫", "🐱", "🐱B", "é", "e\u0301", "\x00", "missing", "\xff"} {
			for _, replacement := range []string{"", "x", "🐶", "🐱🐱", "$&$1", "\x00", "\xff", "\xc0\x80"} {
				rows = append(rows, utf8ReplaceCase{text, needle, replacement})
			}
		}
	}
	for _, row := range utf8TextCases()[65536:] {
		rows = append(rows,
			utf8ReplaceCase{"A🐱" + row.text, "A", "🐶"},
			utf8ReplaceCase{"A🐱B", row.text, "🐶"},
			utf8ReplaceCase{"A🐱B", "", row.text},
		)
	}
	long := strings.Repeat("a¢€🐱", 4096)
	return append(rows,
		utf8ReplaceCase{long, "", "猫"},
		utf8ReplaceCase{long, "¢€", "🐶"},
		utf8ReplaceCase{long, "a", ""},
		utf8ReplaceCase{long, "missing", strings.Repeat("🐶", 1024)},
	)
}

func goUTF8Replace(row utf8ReplaceCase) (ok bool, first, all string) {
	if !utf8.ValidString(row.text) || !utf8.ValidString(row.needle) || !utf8.ValidString(row.replacement) {
		return false, "", ""
	}
	return true, strings.Replace(row.text, row.needle, row.replacement, 1),
		strings.ReplaceAll(row.text, row.needle, row.replacement)
}

const utf8ReplaceEffects = `
function Mark(n:int64):int64{return n;}
function Reset():void{}
function Trace():uint64{return 0;}
function Text():string{Mark(1);return "A🐱B🐱";}
function Needle():string{Mark(2);return "🐱";}
function Replacement():string{Mark(3);return "猫";}
function Observe():[3]uint64{
  Reset();
  const first=Text().replaceUtf8(Needle(),Replacement());
  const all=Text().replaceAllUtf8(Needle(),Replacement());
  Text().replaceAllUtf8(Needle(),Replacement());
  return [Trace(),uint64(first.value.length),uint64(all.value.length)];
}
function result():int64{return 42;}
`
