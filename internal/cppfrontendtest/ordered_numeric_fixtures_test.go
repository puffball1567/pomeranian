package cppfrontendtest

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

const orderedNumericHelpers = `import {clamp,inRange} from "std/numeric";
export function Same<T extends comparable>(a:T,b:T):boolean{return a==b;}
export function Compare<T extends ordered>(a:T,b:T):[6]boolean{return [a==b,a!=b,a<b,a<=b,a>b,a>=b];}
export function Lower<T extends ordered>(a:T,b:T=a):T{return a<=b?a:b;}
export function Forward<T extends ordered,U extends ordered=T>(a:U,b:U):U{return Lower<U>(a,b);}
export function IntegerForward<T extends integer>(a:T,b:T):T{return Forward<T>(a,b);}
export function Minimum<T extends ordered>(head:T,...xs:Array<T>):T{let value=head;for(const item of xs){if(item<value){value=item;}}return value;}
export function Standard<T extends ordered>(a:T,b:T,c:T):T{return clamp<T>(a,b,c);}
export function Text(seed:uint64):string{switch(seed%uint64(5)){case uint64(0):return "";case uint64(1):return "\0";case uint64(2):return "🐱";case uint64(3):return "z\0";default:return formatInteger(seed)+"\0owned-012345678901234567890123456789";}}
`

func orderedNumericFamilies() []collectionFixture {
	var out []collectionFixture
	for _, f := range collectionFixtures() {
		if f.name != "boolean" {
			out = append(out, f)
		}
	}
	return out
}

func orderedNumericDecode(f collectionFixture, value string) string {
	switch f.name {
	case "float32":
		return "bitCast<float32>(uint32(" + value + "))"
	case "float64":
		return "bitCast<float64>(" + value + ")"
	case "string":
		return "API.Text(" + value + ")"
	default:
		return f.name + "(" + value + ")"
	}
}

func orderedNumericFiles() map[string]string {
	var root strings.Builder
	root.WriteString(`import * as API from "./api.kirsrc";import {clamp as limit,inRange} from "std/numeric";`)
	for _, f := range orderedNumericFamilies() {
		fmt.Fprintf(&root, `function Run%s(x:uint64,y:uint64,z:uint64):{values:Array<%s>,flags:[8]boolean}{const a:%s=%s;const b:%s=%s;const c:%s=%s;
const bound:(v:%s,lo:%s,hi:%s)=>%s=limit;
const range:(v:%s,lo:%s,hi:%s)=>boolean=inRange;
const lower:(v:%s,w:%s)=>%s=API.Lower<%s>;
const comparisons=API.Compare(a,b);
return {values:[limit(a,b,c),bound(a,b,c),API.Standard(a,b,c),API.Lower(a),lower(a,b),API.Forward<%s>(a,b),API.Minimum(a,b,c)],flags:[comparisons[0],comparisons[1],comparisons[2],comparisons[3],comparisons[4],comparisons[5],range(a,b,c),API.Same(a,b)]};}
`, f.name, f.name, f.name, orderedNumericDecode(f, "x"), f.name, orderedNumericDecode(f, "y"), f.name, orderedNumericDecode(f, "z"), f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
	}
	root.WriteString(`function Legacy():int64{const f=limit;return f(45,0,42);}function result():int64{return Legacy()+API.IntegerForward(0,1);}`)
	return map[string]string{"core.kirsrc": orderedNumericHelpers, "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": root.String()}
}

func orderedNumericInputs() [][3]uint64 {
	edges := []uint64{0, 1, ^uint64(0), 1 << 63, 0x7f800000, 0xff800000, 0x7fc01234, 0x7f801234, 0x80000000, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff8000000001234, 0x7ff0000000001234}
	var rows [][3]uint64
	for _, n := range edges {
		rows = append(rows, [3]uint64{n, 0, 1}, [3]uint64{1, n, 0}, [3]uint64{0, 1, n}, [3]uint64{n, n, n})
	}
	rng := rand.New(rand.NewSource(823331))
	for i := 0; i < 256; i++ {
		rows = append(rows, [3]uint64{rng.Uint64(), rng.Uint64(), rng.Uint64()})
	}
	return rows
}

type numericOrdered interface {
	fixedInteger | float32 | float64 | string
}

// The reference uses handwritten Go operators and explicit NaN propagation.
// Serialize every selected value, including float payloads and all string bytes.
func handwrittenOrderedNumeric[T numericOrdered](out *strings.Builder, a, b, c T) {
	clamp := func() T {
		for _, v := range []T{a, b, c} {
			if v != v {
				return v
			}
		}
		lo, hi := b, c
		if lo > hi {
			lo, hi = hi, lo
		}
		if a < lo {
			return lo
		}
		if a > hi {
			return hi
		}
		return a
	}
	bounded := clamp()
	lower := b
	if a <= b {
		lower = a
	}
	minimum := a
	for _, v := range []T{b, c} {
		if v < minimum {
			minimum = v
		}
	}
	values := []collectionValue{}
	for _, v := range []T{bounded, bounded, bounded, a, lower, lower, minimum} {
		values = append(values, collectionToken(v))
	}
	writeCollection(out, values)
	lo, hi := b, c
	if lo > hi {
		lo, hi = hi, lo
	}
	for _, flag := range []bool{a == b, a != b, a < b, a <= b, a > b, a >= b, a >= lo && a <= hi, a == b} {
		fmt.Fprint(out, collectionToken(flag).token, " ")
	}
}

func handwrittenOrderedText(seed uint64) string {
	switch seed % 5 {
	case 0:
		return ""
	case 1:
		return "\x00"
	case 2:
		return "🐱"
	case 3:
		return "z\x00"
	default:
		return strconv.FormatUint(seed, 10) + "\x00owned-012345678901234567890123456789"
	}
}

func writeOrderedNumericExpected(out *strings.Builder, row [3]uint64) {
	a, b, c := row[0], row[1], row[2]
	handwrittenOrderedNumeric(out, int8(a), int8(b), int8(c))
	handwrittenOrderedNumeric(out, int16(a), int16(b), int16(c))
	handwrittenOrderedNumeric(out, int32(a), int32(b), int32(c))
	handwrittenOrderedNumeric(out, int64(a), int64(b), int64(c))
	handwrittenOrderedNumeric(out, uint8(a), uint8(b), uint8(c))
	handwrittenOrderedNumeric(out, uint16(a), uint16(b), uint16(c))
	handwrittenOrderedNumeric(out, uint32(a), uint32(b), uint32(c))
	handwrittenOrderedNumeric(out, a, b, c)
	handwrittenOrderedNumeric(out, math.Float32frombits(uint32(a)), math.Float32frombits(uint32(b)), math.Float32frombits(uint32(c)))
	handwrittenOrderedNumeric(out, math.Float64frombits(a), math.Float64frombits(b), math.Float64frombits(c))
	handwrittenOrderedNumeric(out, handwrittenOrderedText(a), handwrittenOrderedText(b), handwrittenOrderedText(c))
	fmt.Fprintln(out, 42)
}
