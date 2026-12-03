package cppfrontendtest

import (
	"fmt"
	"strings"
)

const textValueResult = `{trim:string,start:string,end:string,parts:Array<string>,limited:Array<string>,joined:string,compact:string,fixed:string,empty:string,fixedEmpty:string,rebuilt:string,cleaned:string,original:string,firstOK:boolean,firstValue:string}`

func textValueMethodFiles() map[string]string {
	main := `import {Reference} from "./reference.kirsrc";
function TextCase(value:string,separator:string,limit:int64):` + textValueResult + `{
const parts=value.split(separator);const limited=value.splitN(separator,limit);
const fixed:[3]string=[value,"",separator];const empty:Array<string>=[];const fixedEmpty:[0]string=[];
const first=parts.read(0);
return {trim:value.trimAscii(),start:value.trimAsciiStart(),end:value.trimAsciiEnd(),parts,limited,
joined:limited.join(separator),compact:limited.join(),fixed:fixed.join(separator),empty:empty.join(separator),fixedEmpty:fixedEmpty.join(),
rebuilt:parts.join(separator),cleaned:limited.map((s:string):string=>s.trimAscii()).join("|"),original:value,firstOK:first.ok,firstValue:first.value};}
function ReferenceCase(value:string,separator:string,limit:int64):` + textValueResult + `{return Reference(value,separator,limit);}
function result():int64{return 0;}`
	reference := `import {trimAscii,trimAsciiStart,trimAsciiEnd,split,splitN,join} from "std/text";
export function Reference(value:string,separator:string,limit:int64):` + textValueResult + `{
const parts=split(value,separator);const limited=splitN(value,separator,limit);
const fixed:Array<string>=[value,"",separator];const empty:Array<string>=[];const first=arrayRead(parts,0);
return {trim:trimAscii(value),start:trimAsciiStart(value),end:trimAsciiEnd(value),parts,limited,
joined:join(limited,separator),compact:join(limited),fixed:join(fixed,separator),empty:join(empty,separator),fixedEmpty:join(empty),
rebuilt:join(parts,separator),cleaned:join(map(limited,(s:string):string=>trimAscii(s)),"|"),original:value,firstOK:first.ok,firstValue:first.value};}`
	return map[string]string{"main.kirsrc": main, "reference.kirsrc": reference}
}

var textValueFields = []string{"trim", "start", "end", "parts", "limited", "joined", "compact", "fixed", "empty", "fixedEmpty", "rebuilt", "cleaned", "original", "firstOK", "firstValue"}

func textValueExpected(row standardTextInput) string {
	const spaces = " \t\r\n\v\f"
	parts := handwrittenTextSplit(row.value, row.separator, -1)
	limited := handwrittenTextSplit(row.value, row.separator, row.limit)
	cleaned := make([]string, len(limited))
	for i, s := range limited {
		cleaned[i] = strings.Trim(s, spaces)
	}
	first := ""
	if len(parts) > 0 {
		first = parts[0]
	}
	values := []any{strings.Trim(row.value, spaces), strings.TrimLeft(row.value, spaces), strings.TrimRight(row.value, spaces), parts, limited,
		strings.Join(limited, row.separator), strings.Join(limited, ""), strings.Join([]string{row.value, "", row.separator}, row.separator), "", "",
		strings.Join(parts, row.separator), strings.Join(cleaned, "|"), row.value, len(parts) > 0, first}
	var out strings.Builder
	for _, v := range values {
		if parts, ok := v.([]string); ok {
			fmt.Fprintf(&out, "%d ", len(parts))
			for _, part := range parts {
				fmt.Fprint(&out, collectionToken(part).token, " ")
			}
		} else {
			fmt.Fprint(&out, collectionToken(v).token, " ")
		}
	}
	return out.String()
}
