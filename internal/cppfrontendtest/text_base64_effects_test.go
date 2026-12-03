package cppfrontendtest

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func testTextBase64Effects(t *testing.T) {
	files := map[string]string{
		"core.kirsrc": `import cpp {Next,Traceuint64} from "output";function encodeBase64(this:string):string{Traceuint64(uint64(700));return "custom-"+formatInteger(Next());}export function Custom():string{return "private".encodeBase64();}`,
		"main.kirsrc": `import {Custom} from "./core.kirsrc";import {encodeBase64 as encode,decodeBase64Url as decodeUrl} from "std/text";import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Build(x:int64):string{Traceuint64(uint64(100));return "owned-012345678901234567890-"+formatInteger(Next())+"-"+formatInteger(x)+"\0\xff";}
function Evaluate(x:int64):string{Reset();const raw=Build(x);const e=raw.encodeBase64();const d=Build(x).encodeBase64().value.decodeBase64();
const ud=decodeUrl(Build(x).encodeBase64Url().value);const invalid=(x%2==0?"Zh==":"AAAA\n").decodeBase64();
Build(x).encodeBase64Url();const wrapped=encode(Build(x));const maybe=x%3==0?Build(x).encodeBase64Url():raw.encodeBase64Url();const custom=Custom();
return e.value+"|"+d.value+"|"+ud.value+"|"+(invalid.ok?"1":"0")+"|"+invalid.value+"|"+wrapped.value+"|"+raw+"|"+maybe.value+"|"+custom+"|"+formatInteger(Calls());}
function result():int64{return 0;}`,
	}
	var bindings []outBinding
	for _, b := range outResultBindings() {
		if b.Name == "Reset" || b.Name == "Next" || b.Name == "Calls" {
			bindings = append(bindings, b)
		}
	}
	for _, b := range optionalKnownBindings() {
		if b.Name == "Traceuint64" {
			bindings = append(bindings, b)
		}
	}
	checkMutableNativeFiles(t, files, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		var calls uint64
		next := func() uint64 { calls++; return calls }
		build := func() string {
			fmt.Fprint(&out, "100 ")
			return fmt.Sprint("owned-012345678901234567890-", next(), "-", x, "\x00\xff")
		}
		raw := build()
		d := build()
		ud := build()
		build()
		wrapped := build()
		maybe := raw
		if x%3 == 0 {
			maybe = build()
		}
		fmt.Fprint(&out, "700 ")
		custom := fmt.Sprint("custom-", next())
		encode := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
		url := base64.RawURLEncoding.EncodeToString([]byte(maybe))
		fmt.Fprint(&out, encode(raw), "|", d, "|", ud, "|0||", encode(wrapped), "|", raw, "|", url, "|", custom, "|", calls)
		return out.String()
	})
}
