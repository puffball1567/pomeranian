package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericExtremaBody = `{return [min(a),max(a),min(a,b),max(a,b),min(b,a),max(b,a),min(a,b,a),max(a,b,a)];}`

func genericBuiltinHelpers() string {
	var s strings.Builder
	for _, entry := range []struct{ name, constraint string }{{"General", "number"}, {"Integer", "integer"}, {"Signed", "signedInteger"}, {"Unsigned", "unsignedInteger"}, {"Floating", "floating"}} {
		fmt.Fprintf(&s, "export function %sExtrema<T extends %s>(a:T,b:T):[8]T%s\n", entry.name, entry.constraint, genericExtremaBody)
	}
	s.WriteString(`
export function Minimum<T extends number = int64>(a:T,b:T=a):T{return min(a,b);}
export function MathValues<T extends floating>(a:T,b:T):[9]T{return [abs(a),floor(a),ceil(a),trunc(a),round(a),min(abs(a),abs(b)),max(floor(a),ceil(b)),round(min(a,b)),abs(max(a,b))];}
export function Predicates<T extends floating>(a:T):[4]boolean{return [isFinite(a),isNaN(a),isInfinite(a),signBit(a)];}
export function Rounded<T extends floating = float64>(a:T):T{return round(a);}
export function Pop<T extends unsignedInteger = uint64>(a:T):int64{return popcount(a);}
export function Counts<T extends unsignedInteger>(a:T,b:T):[9]int64{return [popcount(a),countLeadingZeros(a),countTrailingZeros(a),popcount(b),countLeadingZeros(b),countTrailingZeros(b),popcount(a^b),countLeadingZeros(a|b),countTrailingZeros(a&b)];}
`)
	return s.String()
}

func genericBuiltinFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for i, f := range numericConstraintFamilies() {
		if i < 8 {
			kind, extra, init, fields := "Signed", "", "", ""
			if i >= 4 {
				kind = "Unsigned"
				extra = ",counts:[10]int64"
				init = fmt.Sprintf("const pop:(x:%s)=>int64=API.Pop;const counts=API.Counts(a,b);", f.name)
				fields = ",counts:[...counts,pop(a)]"
			}
			fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64):{values:[25]%s%s}{const a:%s=%s;const b:%s=%s;const general=API.GeneralExtrema(a,b);const integer=API.IntegerExtrema(a,b);const specific=API.%sExtrema(a,b);%sreturn {values:[...general,API.Minimum(a),...integer,...specific]%s};}
`, f.name, f.name, extra, f.name, orderedNumericDecode(f, "x"), f.name, orderedNumericDecode(f, "y"), kind, init, fields)
		} else {
			fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64):{values:[27]%s,flags:[4]boolean}{const a:%s=%s;const b:%s=%s;const general=API.GeneralExtrema(a,b);const specific=API.FloatingExtrema(a,b);const values=API.MathValues(a,b);const rounded:(x:%s)=>%s=API.Rounded;return {values:[...general,API.Minimum(a),...specific,...values,rounded(a)],flags:API.Predicates(a)};}
`, f.name, f.name, f.name, orderedNumericDecode(f, "x"), f.name, orderedNumericDecode(f, "y"), f.name, f.name)
		}
	}
	s.WriteString(`function Legacy():int64{const rounded=API.Rounded;const pop=API.Pop;return rounded(41.5)==42.0&&pop(uint64(0))==0?API.Minimum(42):0;}function result():int64{return Legacy();}`)
	return map[string]string{"core.kirsrc": genericBuiltinHelpers(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}

func genericBuiltinInputs() []floatingMathInput {
	rows := append([]floatingMathInput{}, floatingMathInputs()...)
	for _, r := range genericUpdateInputs() {
		rows = append(rows, floatingMathInput{r[0], r[1], uint32(r[0]), uint32(r[1])})
	}
	return rows
}
