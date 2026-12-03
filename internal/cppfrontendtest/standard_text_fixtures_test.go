package cppfrontendtest

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

const standardTextImports = `import {isEmpty,isBlankAscii,trimAscii,trimAsciiStart,trimAsciiEnd,stripPrefix,stripSuffix,cut,cutLast,split,splitN} from "std/text";
import {trimAscii as trimmed} from "std/text";`

const standardTextSource = standardTextImports + `
function TextCase(value:string,separator:string,limit:int64):{
 empty:boolean,blank:boolean,trim:string,start:string,end:string,prefix:string,suffix:string,
 firstBefore:string,firstAfter:string,firstFound:boolean,lastBefore:string,lastAfter:string,lastFound:boolean,
 parts:Array<string>,limited:Array<string>,alias:string
}{
 const first=cut(value,separator);const last=cutLast(value,separator);
 return {empty:isEmpty(value),blank:isBlankAscii(value),trim:trimAscii(value),start:trimAsciiStart(value),end:trimAsciiEnd(value),
 prefix:stripPrefix(value,separator),suffix:stripSuffix(value,separator),firstBefore:first.before,firstAfter:first.after,firstFound:first.found,
 lastBefore:last.before,lastAfter:last.after,lastFound:last.found,parts:split(value,separator),limited:splitN(value,separator,limit),alias:trimmed(value)};
}
function result():int64{return len(trimAscii("  value  "));}`

var standardTextFields = []string{"empty", "blank", "trim", "start", "end", "prefix", "suffix", "firstBefore", "firstAfter", "firstFound", "lastBefore", "lastAfter", "lastFound", "parts", "limited", "alias"}

type standardTextInput struct {
	value, separator string
	limit            int64
}

func standardTextInputs() []standardTextInput {
	seeds := [][2]string{{"", ""}, {"", "x"}, {"abc", ""}, {"a,b,", ","}, {",a,,b", ","}, {"aaaaa", "aa"}, {"::abc::", "::"}, {"\x00a\x00", "\x00"}, {"\xff\x80bad\x00", ""}, {" \t\r\n\v\fhello \t", " "}, {" \t\r\n\v\f", "\t"}, {"\u00a0x\u3000", "x"}, {"🐱🐱", "🐱"}, {"🐱", ""}, {strings.Repeat("a,b\x00🐱", 40), ","}, {"owned-012345678901234567890", "longer-missing-owned-012345678901234567890"}}
	limits := []int64{math.MinInt64, -2, -1, 0, 1, 2, 3, 8, math.MaxInt64}
	var rows []standardTextInput
	for _, seed := range seeds {
		for _, limit := range limits {
			rows = append(rows, standardTextInput{seed[0], seed[1], limit})
		}
	}
	rng := rand.New(rand.NewSource(23174591))
	for len(rows) < 384 {
		data := make([]byte, rng.Intn(129))
		for i := range data {
			data[i] = byte(rng.Intn(256))
		}
		sep := make([]byte, rng.Intn(5))
		for i := range sep {
			sep[i] = byte(rng.Intn(256))
		}
		if len(data) > 0 && rng.Intn(2) == 0 {
			at := rng.Intn(len(data))
			end := at + 1 + rng.Intn(len(data)-at)
			sep = append([]byte(nil), data[at:end]...)
		}
		rows = append(rows, standardTextInput{string(data), string(sep), limits[rng.Intn(len(limits))]})
	}
	return rows
}

// Compute the unlimited partition first, then coalesce its suffix. This is
// independent of the source implementation's bounded cursor scan. Empty
// separators deliberately split bytes, not Go runes or JavaScript UTF-16.
func handwrittenTextSplit(value, separator string, limit int64) []string {
	if limit == 0 {
		return nil
	}
	var parts []string
	if separator == "" {
		for _, b := range []byte(value) {
			parts = append(parts, string([]byte{b}))
		}
	} else {
		parts = strings.Split(value, separator)
	}
	if limit > 0 && limit < int64(len(parts)) {
		n := int(limit)
		parts = append(parts[:n-1], strings.Join(parts[n-1:], separator))
	}
	return parts
}

func standardTextExpected(row standardTextInput) string {
	const spaces = " \t\r\n\v\f"
	firstBefore, firstAfter, firstFound := strings.Cut(row.value, row.separator)
	lastBefore, lastAfter, lastFound := row.value, "", false
	if at := strings.LastIndex(row.value, row.separator); at >= 0 {
		lastBefore, lastAfter, lastFound = row.value[:at], row.value[at+len(row.separator):], true
	}
	values := []any{row.value == "", strings.Trim(row.value, spaces) == "", strings.Trim(row.value, spaces), strings.TrimLeft(row.value, spaces), strings.TrimRight(row.value, spaces), strings.TrimPrefix(row.value, row.separator), strings.TrimSuffix(row.value, row.separator), firstBefore, firstAfter, firstFound, lastBefore, lastAfter, lastFound, handwrittenTextSplit(row.value, row.separator, -1), handwrittenTextSplit(row.value, row.separator, row.limit), strings.Trim(row.value, spaces)}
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
	out.WriteByte('\n')
	return out.String()
}
