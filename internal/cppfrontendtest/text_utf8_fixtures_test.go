package cppfrontendtest

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const textUTF8Result = `{valid:boolean,countOK:boolean,count:int64,decodeOK:boolean,points:Array<uint32>,encodeOK:boolean,encoded:string}`
const textUTF8BulkResult = `{encodeOK:boolean,decodeOK:boolean,countOK:boolean,count:int64,bytes:string,points:Array<uint32>}`

func textUTF8Files() map[string]string {
	return map[string]string{
		"main.kirsrc": `import {Reference,Bulk} from "./api.kirsrc";
function Run(value:string,points:Array<uint32>):` + textUTF8Result + `{const d=value.decodeUtf8();const c=value.countUtf8CodePoints();const e=points.encodeUtf8();return {valid:value.isValidUtf8(),countOK:c.ok,count:c.value,decodeOK:d.ok,points:d.value,encodeOK:e.ok,encoded:e.value};}
function ReferenceCase(value:string,points:Array<uint32>):` + textUTF8Result + `{return Reference(value,points);}
function AllScalars(points:Array<uint32>):` + textUTF8BulkResult + `{return Bulk(points);}function result():int64{return 42;}`,
		"core.kirsrc": `import {isValidUtf8,countUtf8CodePoints as count,decodeUtf8 as decode,encodeUtf8 as encode} from "std/text";
export function Reference(value:string,points:Array<uint32>):` + textUTF8Result + `{const decoder:(value:string)=>{ok:boolean,value:Array<uint32>}=decode;const encoder:(points:Array<uint32>)=>{ok:boolean,value:string}=encode;const d=decoder(value);const c=count(value);const e=encoder(points);return {valid:isValidUtf8(value),countOK:c.ok,count:c.value,decodeOK:d.ok,points:d.value,encodeOK:e.ok,encoded:e.value};}
export function Bulk(points:Array<uint32>):` + textUTF8BulkResult + `{const e=encode(points);const d=e.value.decodeUtf8();const c=e.value.countUtf8CodePoints();return {encodeOK:e.ok,decodeOK:d.ok,countOK:c.ok,count:c.value,bytes:e.value,points:d.value};}`,
		"left.kirsrc": `export * from "./core.kirsrc";`, "right.kirsrc": `export * from "./core.kirsrc";`, "api.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";`}
}

type utf8Case struct {
	text   string
	points []uint32
}

func utf8TextCases() []utf8Case {
	rows := make([]utf8Case, 0, 70000)
	for hi := 0; hi < 256; hi++ {
		for lo := 0; lo < 256; lo++ {
			rows = append(rows, utf8Case{string([]byte{byte(hi), byte(lo)}), []uint32{uint32(hi), uint32(lo)}})
		}
	}
	for _, lead := range []byte{0xe0, 0xe1, 0xed, 0xef, 0xf0, 0xf1, 0xf4, 0xf5} {
		for b := 0; b < 256; b++ {
			s := []byte{lead, byte(b), 0x80}
			if lead >= 0xf0 {
				s = append(s, 0x80)
			}
			rows = append(rows, utf8Case{string(s), []uint32{0, 0xfffd, 0x10ffff}})
		}
	}
	for p := uint32(0xd800); p <= 0xdfff; p++ {
		rows = append(rows, utf8Case{"prefix-🐱", []uint32{65, p, 66}})
	}
	for _, points := range [][]uint32{nil, {}, {0}, {0xfffd}, {0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xe000, 0xffff, 0x10000, 0x10ffff}, {0x110000}, {0xffffffff}, {65, 0x80000000, 66}, {0xdfff, 65}, {65, 0xd800}} {
		for _, text := range []string{"", "ascii\x00", "日本語🐱", "\xef\xbf\xbd", "\xed\xa0\x80", "\xf4\x90\x80\x80", "\xc0\x80", "\x80", "\xf0\x80\x80\xaf"} {
			rows = append(rows, utf8Case{text, points})
		}
	}
	for _, r := range []rune{0x80, 0x7ff, 0x800, 0xd7ff, 0xe000, 0xffff, 0x10000, 0x10ffff, 0xfffd} {
		text := string(r)
		for i := 0; i <= len(text); i++ {
			rows = append(rows, utf8Case{text[:i], []uint32{uint32(r)}})
		}
	}
	for _, n := range []int{4095, 4096, 4097, 65536} {
		rows = append(rows, utf8Case{strings.Repeat("🐱", n), []uint32{0, 0xfffd, 0x1f431}})
	}
	return rows
}
func goUTF8Encode(points []uint32) (bool, string) {
	var out []byte
	for _, p := range points {
		if p > utf8.MaxRune || !utf8.ValidRune(rune(p)) {
			return false, ""
		}
		out = utf8.AppendRune(out, rune(p))
	}
	return true, string(out)
}
func goUTF8Decode(text string) (bool, []uint32) {
	if !utf8.ValidString(text) {
		return false, nil
	}
	var out []uint32
	for len(text) > 0 {
		p, n := utf8.DecodeRuneInString(text)
		out = append(out, uint32(p))
		text = text[n:]
	}
	return true, out
}
func writeUTF8Points(out *strings.Builder, points []uint32) {
	fmt.Fprint(out, len(points), " ")
	for _, p := range points {
		fmt.Fprint(out, p, " ")
	}
}
func utf8Expected(out *strings.Builder, row utf8Case) {
	ok, points := goUTF8Decode(row.text)
	count := 0
	if ok {
		count = utf8.RuneCountInString(row.text)
	}
	flag := 0
	if ok {
		flag = 1
	}
	fmt.Fprint(out, flag, " ", flag, " ", count, " ", flag, " ")
	writeUTF8Points(out, points)
	e, text := goUTF8Encode(row.points)
	ef := 0
	if e {
		ef = 1
	}
	fmt.Fprint(out, ef, " ", collectionToken(text).token, " ")
}
