package cppfrontendtest

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

const textBase64Result = `{eOK:boolean,e:string,dOK:boolean,d:string,rOK:boolean,r:string,ueOK:boolean,ue:string,udOK:boolean,ud:string,urOK:boolean,ur:string,canonical:string,ucanonical:string,mapped:string,original:string}`

var textBase64Fields = []string{"eOK", "e", "dOK", "d", "rOK", "r", "ueOK", "ue", "udOK", "ud", "urOK", "ur", "canonical", "ucanonical", "mapped", "original"}

func textBase64Files() map[string]string {
	main := `import {Reference} from "./reference.kirsrc";
function TextCase(value:string,separator:string,limit:int64):` + textBase64Result + `{
const e=value.encodeBase64();const d=separator["decodeBase64"]();const r=e.value.decodeBase64();
const ue=value.encodeBase64Url();const ud=separator.decodeBase64Url();const ur=ue.value.decodeBase64Url();
const records:Array<{ok:boolean,value:string}>=[e,d,ue,ud];
return {eOK:e.ok,e:e.value,dOK:d.ok,d:d.value,rOK:r.ok,r:r.value,ueOK:ue.ok,ue:ue.value,udOK:ud.ok,ud:ud.value,urOK:ur.ok,ur:ur.value,
canonical:d.value.encodeBase64().value,ucanonical:ud.value.encodeBase64Url().value,mapped:records.map((r:{ok:boolean,value:string}):string=>r.value.encodeHex().value).join("|"),original:value};}
function ReferenceCase(value:string,separator:string,limit:int64):` + textBase64Result + `{return Reference(value,separator,limit);}
function result():int64{return 0;}`
	reference := `import {encodeBase64 as encode,decodeBase64 as decode,encodeBase64Url as encodeUrl,decodeBase64Url as decodeUrl,encodeHex,join} from "std/text";
export function Reference(value:string,separator:string,limit:int64):` + textBase64Result + `{
const encoder:(value:string)=>{ok:boolean,value:string}=encode;const urlDecoder:(value:string)=>{ok:boolean,value:string}=decodeUrl;
const e=encoder(value);const d=decode(separator);const r=decode(e.value);const ue=encodeUrl(value);const ud=urlDecoder(separator);const ur=decodeUrl(ue.value);
const records:Array<{ok:boolean,value:string}>=[e,d,ue,ud];
return {eOK:e.ok,e:e.value,dOK:d.ok,d:d.value,rOK:r.ok,r:r.value,ueOK:ue.ok,ue:ue.value,udOK:ud.ok,ud:ud.value,urOK:ur.ok,ur:ur.value,
canonical:encode(d.value).value,ucanonical:encodeUrl(ud.value).value,mapped:join(map(records,(r:{ok:boolean,value:string}):string=>encodeHex(r.value).value),"|"),original:value};}`
	return map[string]string{"main.kirsrc": main, "reference.kirsrc": reference}
}

func textBase64Inputs() []standardTextInput {
	rows := standardTextInputs()
	for high := 0; high < 256; high++ {
		for low := 0; low < 256; low++ {
			value := string([]byte{byte(high), byte(low)})
			rows = append(rows, standardTextInput{value, base64.StdEncoding.EncodeToString([]byte(value)), 0})
		}
	}
	// All pairs of sextets exercise the one-byte canonical-tail restriction.
	for _, alphabet := range []string{"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/", "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"} {
		for a := 0; a < 64; a++ {
			for b := 0; b < 64; b++ {
				tail := string([]byte{alphabet[a], alphabet[b]})
				rows = append(rows, standardTextInput{tail, tail, 0}, standardTextInput{tail, tail + "==", 0})
			}
		}
		for _, prefix := range []string{"AA", "AB", "zz"} {
			for c := 0; c < 64; c++ {
				tail := prefix + string(alphabet[c])
				rows = append(rows, standardTextInput{tail, tail, 0}, standardTextInput{tail, tail + "=", 0})
			}
		}
	}
	var all strings.Builder
	for i := 0; i < 256; i++ {
		all.WriteByte(byte(i))
	}
	for _, value := range []string{"", "f", "fo", "foo", "foob", "fooba", "foobar", "\xfb\xff\xff", "\x00\xff\x80", "owned-012345678901234567890\x00\xff", all.String(), strings.Repeat(all.String(), 3)} {
		for _, encoding := range []*base64.Encoding{base64.StdEncoding, base64.RawURLEncoding} {
			rows = append(rows, standardTextInput{value, encoding.EncodeToString([]byte(value)), 0})
		}
	}
	for _, input := range []string{"A", "AA", "AAA", "AAAA", "=", "==", "===", "====", "A===", "AA=A", "=AAA", "Zg==", "Zg", "Zh==", "Zh", "Zm8=", "Zm9=", "Zm9", "AA==AA==", "AA===", "AA==x", "AA==\n", "\r\nAA==", "AA\r\nAA", "AA AA", "\tAAAA", "\x00AAA", "\xffAAA", "////", "____", "++++", "----", "Zm9v=", "Zm9v\n", "Ｚｇ=="} {
		rows = append(rows, standardTextInput{all.String(), input, 0})
	}
	for i := 0; i < 32; i++ {
		input := strings.Repeat("AAAA", 32)
		input = input[:i*4] + "AA!A" + input[i*4+4:]
		rows = append(rows, standardTextInput{"owned-012345678901234567890", input, 0})
	}
	return rows
}

func referenceBase64Decode(value string, url bool) (string, bool) {
	if strings.ContainsAny(value, "\r\n") {
		return "", false
	}
	encoding := base64.StdEncoding.Strict()
	if url {
		encoding = base64.RawURLEncoding.Strict()
	}
	decoded, err := encoding.DecodeString(value)
	if err != nil {
		return "", false
	}
	return string(decoded), true
}

func textBase64Expected(row standardTextInput) string {
	e := base64.StdEncoding.EncodeToString([]byte(row.value))
	ue := base64.RawURLEncoding.EncodeToString([]byte(row.value))
	d, dOK := referenceBase64Decode(row.separator, false)
	ud, udOK := referenceBase64Decode(row.separator, true)
	var mapped []string
	for _, s := range []string{e, d, ue, ud} {
		mapped = append(mapped, hex.EncodeToString([]byte(s)))
	}
	values := []any{true, e, dOK, d, true, row.value, true, ue, udOK, ud, true, row.value, base64.StdEncoding.EncodeToString([]byte(d)), base64.RawURLEncoding.EncodeToString([]byte(ud)), strings.Join(mapped, "|"), row.value}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}
