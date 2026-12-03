package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

func testIntegerConversionEffects(t *testing.T) {
	source := `import cpp {Reset,Next,Calls,Traceuint64} from "output";
function Build(x:int64):int64{Traceuint64(uint64(100));Next();return x;}
function Evaluate(x:int64):string{Reset();const first=tryInteger<int8>(Build(x));const sat=saturatingInteger<uint8>(Build(x));const wide=tryInteger<uint64>(Build(x));
tryInteger<int8>(Build(x));saturatingInteger<int8>(Build(x));const maybe=x%2==0?tryInteger<int8>(Build(x)):tryInteger<int8>(x);
const values:[7]uint64=[first.ok?uint64(1):uint64(0),uint64(first.value),uint64(sat),wide.ok?uint64(1):uint64(0),wide.value,maybe.ok?uint64(1):uint64(0),uint64(maybe.value)];
return values.map((v:uint64):string=>formatInteger(v)).join("|")+"|"+formatInteger(Calls());}function result():int64{return 0;}`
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
	checkMutableNativeFiles(t, map[string]string{"main.kirsrc": source}, bindings, "testdata/out_result.c", "testdata/out_result.cpp", func(x int64) string {
		var out strings.Builder
		calls := 5
		if x%2 == 0 {
			calls++
		}
		for i := 0; i < calls; i++ {
			fmt.Fprint(&out, "100 ")
		}
		first := integerConversionExpected(uint64(x), 3, 0)
		sat := integerConversionExpected(uint64(x), 3, 4)
		wide := integerConversionExpected(uint64(x), 3, 7)
		fmt.Fprint(&out, strings.Join([]string{first[0], first[1], sat[2], wide[0], wide[1], first[0], first[1]}, "|"), "|", calls)
		return out.String()
	})
}
