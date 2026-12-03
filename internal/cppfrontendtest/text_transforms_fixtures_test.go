package cppfrontendtest

import (
	"fmt"
	"strings"
)

const textTransformResult = `{lower:string,upper:string,prefix:string,suffix:string,firstBefore:string,firstAfter:string,firstFound:boolean,lastBefore:string,lastAfter:string,lastFound:boolean,lowerTwice:string,upperTwice:string,folded:string,peeled:string,pair:string,original:string}`

func textTransformFiles() map[string]string {
	main := `import {Reference} from "./reference.kirsrc";
function TextCase(value:string,separator:string,limit:int64):` + textTransformResult + `{
const first=value.cut(separator);const last=value["cutLast"](separator);const pair:Array<string>=[value,separator];
return {lower:value.toLowerAscii(),upper:value.toUpperAscii(),prefix:value.stripPrefix(separator),suffix:value.stripSuffix(separator),
firstBefore:first.before,firstAfter:first.after,firstFound:first.found,lastBefore:last.before,lastAfter:last.after,lastFound:last.found,
lowerTwice:value.toLowerAscii().toLowerAscii(),upperTwice:value.toUpperAscii().toUpperAscii(),folded:value.toUpperAscii().toLowerAscii(),
peeled:value.stripPrefix(separator).stripSuffix(separator),pair:pair.map((s:string):string=>s.toLowerAscii()).join("|"),original:value};}
function ReferenceCase(value:string,separator:string,limit:int64):` + textTransformResult + `{return Reference(value,separator,limit);}
function result():int64{return 0;}`
	reference := `import {toLowerAscii,toUpperAscii,stripPrefix,stripSuffix,cut,cutLast,join} from "std/text";
export function Reference(value:string,separator:string,limit:int64):` + textTransformResult + `{
const first=cut(value,separator);const last=cutLast(value,separator);const pair:Array<string>=[value,separator];
return {lower:toLowerAscii(value),upper:toUpperAscii(value),prefix:stripPrefix(value,separator),suffix:stripSuffix(value,separator),
firstBefore:first.before,firstAfter:first.after,firstFound:first.found,lastBefore:last.before,lastAfter:last.after,lastFound:last.found,
lowerTwice:toLowerAscii(toLowerAscii(value)),upperTwice:toUpperAscii(toUpperAscii(value)),folded:toLowerAscii(toUpperAscii(value)),
peeled:stripSuffix(stripPrefix(value,separator),separator),pair:join(map(pair,(s:string):string=>toLowerAscii(s)),"|"),original:value};}`
	return map[string]string{"main.kirsrc": main, "reference.kirsrc": reference}
}

var textTransformFields = []string{"lower", "upper", "prefix", "suffix", "firstBefore", "firstAfter", "firstFound", "lastBefore", "lastAfter", "lastFound", "lowerTwice", "upperTwice", "folded", "peeled", "pair", "original"}

func textTransformInputs() []standardTextInput {
	var rows []standardTextInput
	seen := map[[2]string]bool{}
	for _, r := range standardTextInputs() {
		key := [2]string{r.value, r.separator}
		if !seen[key] {
			seen[key] = true
			rows = append(rows, r)
		}
	}
	var all strings.Builder
	for i := 0; i < 256; i++ {
		b := byte(i)
		all.WriteByte(b)
		rows = append(rows, standardTextInput{string([]byte{b}) + "Az-aZ\x00" + string([]byte{b}), string([]byte{b}), int64(i)})
	}
	for _, sep := range []string{"", all.String(), "\x00", "Az"} {
		rows = append(rows, standardTextInput{all.String(), sep, 0})
	}
	return rows
}

func handwrittenAsciiCase(value string, upper bool) string {
	data := []byte(value)
	from, to, delta := byte('A'), byte('Z'), int('a'-'A')
	if upper {
		from, to, delta = 'a', 'z', -delta
	}
	for i, b := range data {
		if b >= from && b <= to {
			data[i] = byte(int(b) + delta)
		}
	}
	return string(data)
}

func textTransformExpected(row standardTextInput) string {
	firstBefore, firstAfter, firstFound := strings.Cut(row.value, row.separator)
	lastBefore, lastAfter, lastFound := row.value, "", false
	if p := strings.LastIndex(row.value, row.separator); p >= 0 {
		lastBefore, lastAfter, lastFound = row.value[:p], row.value[p+len(row.separator):], true
	}
	lower, upper := handwrittenAsciiCase(row.value, false), handwrittenAsciiCase(row.value, true)
	values := []any{lower, upper, strings.TrimPrefix(row.value, row.separator), strings.TrimSuffix(row.value, row.separator),
		firstBefore, firstAfter, firstFound, lastBefore, lastAfter, lastFound, handwrittenAsciiCase(lower, false), handwrittenAsciiCase(upper, true), handwrittenAsciiCase(upper, false),
		strings.TrimSuffix(strings.TrimPrefix(row.value, row.separator), row.separator), strings.Join([]string{lower, handwrittenAsciiCase(row.separator, false)}, "|"), row.value}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}
