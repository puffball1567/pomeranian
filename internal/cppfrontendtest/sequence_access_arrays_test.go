package cppfrontendtest

import (
	"fmt"
	"math/big"
	"reflect"
	"strings"
	"testing"
)

func sequenceReferencePosition(typ string, raw uint64, length int, relative bool) int {
	n := new(big.Int)
	switch typ {
	case "int8":
		n.SetInt64(int64(int8(raw)))
	case "int16":
		n.SetInt64(int64(int16(raw)))
	case "int32":
		n.SetInt64(int64(int32(raw)))
	case "int64":
		n.SetInt64(int64(raw))
	case "uint8":
		n.SetUint64(uint64(uint8(raw)))
	case "uint16":
		n.SetUint64(uint64(uint16(raw)))
	case "uint32":
		n.SetUint64(uint64(uint32(raw)))
	case "uint64":
		n.SetUint64(raw)
	default:
		panic("unknown index type")
	}
	bound := big.NewInt(int64(length))
	if relative && n.Sign() < 0 {
		n.Add(n, bound)
	}
	if n.Sign() < 0 || n.Cmp(bound) >= 0 {
		return -1
	}
	return int(n.Int64())
}

func sequenceArrayFiles() map[string]string {
	var source strings.Builder
	var names []string
	for _, b := range optionalKnownBindings() {
		names = append(names, b.Name)
	}
	fmt.Fprintf(&source, `import cpp {%s} from "output";function Tracefloat32(v:float32):void{Bitsfloat32(bitCast<uint32>(v));}function Tracefloat64(v:float64):void{Bitsfloat64(bitCast<uint64>(v));}`, strings.Join(names, ","))
	for _, f := range collectionFixtures() {
		r := strings.NewReplacer("$T", f.name, "$A", strings.ReplaceAll(f.items[0], "seed", "x"), "$B", strings.ReplaceAll(f.items[0], "seed", "y"))
		source.WriteString(r.Replace(`function Run$T(x:uint64,y:uint64):void{const a:$T=$A;const b:$T=$B;const xs:Array<$T>=[a,b,a];const fixed:[3]$T=[a,b,a];const empty:Array<$T>=[];const zero:[0]$T=[];
Traceint64(xs.length);Traceint64(fixed["length"]);Traceint64(empty.length);Traceint64(zero.length);Traceint64(xs.append(b).length);Traceint64(xs.length);`))
		for _, index := range extractIndexTypes {
			for _, receiver := range []string{"xs", "fixed", "empty", "zero"} {
				fmt.Fprintf(&source, `{const item=%s.at(%s(x));Traceuint64(item.ok?uint64(1):uint64(0));Trace%s(item.value);}`, receiver, index, f.name)
			}
		}
		source.WriteString("}")
	}
	source.WriteString(`function result():int64{return 0;}`)
	return map[string]string{"main.kirsrc": source.String()}
}

func sequenceArrayExpected(a, b collectionValue, x uint64) []collectionValue {
	var out []collectionValue
	for _, n := range []int64{3, 3, 0, 0, 4, 3} {
		out = append(out, collectionToken(n))
	}
	zero := collectionToken(reflect.Zero(reflect.TypeOf(a.value)).Interface())
	for _, index := range extractIndexTypes {
		for _, values := range [][]collectionValue{{a, b, a}, {a, b, a}, nil, nil} {
			pos := sequenceReferencePosition(index, x, len(values), true)
			value := zero
			if pos >= 0 {
				value = values[pos]
			}
			out = append(out, collectionToken(pos >= 0), value)
		}
	}
	return out
}

func testSequenceArrays(t *testing.T) {
	checkSavedRestValueMatrix(t, sequenceArrayFiles(), 70, sequenceArrayExpected)
}
