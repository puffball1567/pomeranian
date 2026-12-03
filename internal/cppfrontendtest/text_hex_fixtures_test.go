package cppfrontendtest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

const textHexResult = `{encodeOK:boolean,encoded:string,decodeOK:boolean,decoded:string,roundOK:boolean,round:string,upperOK:boolean,upper:string,canonical:string,mapped:string,original:string}`

var textHexFields = []string{"encodeOK", "encoded", "decodeOK", "decoded", "roundOK", "round", "upperOK", "upper", "canonical", "mapped", "original"}

func textHexFiles() map[string]string {
	main := `import {Reference} from "./reference.kirsrc";
function TextCase(value:string,separator:string,limit:int64):` + textHexResult + `{
const enc=value.encodeHex();const dec=separator["decodeHex"]();const round=enc.value.decodeHex();const upper=enc.value.toUpperAscii().decodeHex();
const records:Array<{ok:boolean,value:string}>=[enc,dec];
return {encodeOK:enc.ok,encoded:enc.value,decodeOK:dec.ok,decoded:dec.value,roundOK:round.ok,round:round.value,upperOK:upper.ok,upper:upper.value,
canonical:dec.value.encodeHex().value,mapped:records.map((r:{ok:boolean,value:string}):string=>r.value.encodeHex().value).join("|"),original:value};}
function ReferenceCase(value:string,separator:string,limit:int64):` + textHexResult + `{return Reference(value,separator,limit);}
function result():int64{return 0;}`
	reference := `import {encodeHex as encode,decodeHex as decode,toUpperAscii,join} from "std/text";
export function Reference(value:string,separator:string,limit:int64):` + textHexResult + `{
const encoder:(value:string)=>{ok:boolean,value:string}=encode;
const enc=encoder(value);const dec=decode(separator);const round=decode(enc.value);const upper=decode(toUpperAscii(enc.value));
const records:Array<{ok:boolean,value:string}>=[enc,dec];
return {encodeOK:enc.ok,encoded:enc.value,decodeOK:dec.ok,decoded:dec.value,roundOK:round.ok,round:round.value,upperOK:upper.ok,upper:upper.value,
canonical:encode(dec.value).value,mapped:join(map(records,(r:{ok:boolean,value:string}):string=>encode(r.value).value),"|"),original:value};}`
	return map[string]string{"main.kirsrc": main, "reference.kirsrc": reference}
}

func textHexInputs() []standardTextInput {
	rows := standardTextInputs()
	// Every possible two-byte decoder input includes all valid case mixtures
	// and all invalid byte positions, without invoking a crashing path.
	for high := 0; high < 256; high++ {
		for low := 0; low < 256; low++ {
			value := string([]byte{byte(high), byte(low)})
			rows = append(rows, standardTextInput{value, value, 0})
		}
	}
	var all strings.Builder
	for i := 0; i < 256; i++ {
		all.WriteByte(byte(i))
	}
	for _, input := range []string{"", hex.EncodeToString([]byte(all.String())), strings.ToUpper(hex.EncodeToString([]byte(all.String()))), "0", "f", "0x00", "00 0", "\n00", "00\n", "+0", "-0", "００", "ff\x00", "00112233445566778899aabbccddeeffGG", "00112233445566778899aabbccddeeff0"} {
		rows = append(rows, standardTextInput{all.String(), input, 0})
	}
	for i := 0; i < 32; i++ {
		input := strings.Repeat("aF", 32)
		input = input[:i*2] + "g0" + input[i*2+2:]
		rows = append(rows, standardTextInput{"owned-012345678901234567890\x00\xff", input, 0})
	}
	return rows
}

func textHexExpected(row standardTextInput) string {
	enc := hex.EncodeToString([]byte(row.value))
	decoded, err := hex.DecodeString(row.separator)
	// The API never publishes a partially decoded prefix.
	if err != nil {
		decoded = nil
	}
	value := string(decoded)
	values := []any{true, enc, err == nil, value, true, row.value, true, row.value, hex.EncodeToString(decoded), hex.EncodeToString([]byte(enc)) + "|" + hex.EncodeToString(decoded), row.value}
	var out strings.Builder
	for _, v := range values {
		fmt.Fprint(&out, collectionToken(v).token, " ")
	}
	return out.String()
}
