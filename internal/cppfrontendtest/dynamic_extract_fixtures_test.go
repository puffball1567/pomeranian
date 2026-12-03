package cppfrontendtest

import (
	"fmt"
	"math/rand"
	"strings"
)

var extractIndexTypes = []string{"int8", "int16", "int32", "int64", "uint8", "uint16", "uint32", "uint64"}

func dynamicExtractSource() string {
	var out strings.Builder
	out.WriteString(dynamicCollectionSource())
	out.WriteString(`
function PopRest<T>(xs:Array<T>):Array<T>{return arrayPop(xs).rest;}
function ShiftRest<T>(xs:Array<T>):Array<T>{return arrayShift(xs).rest;}
function RemoveRest<T>(xs:Array<T>,i:int64):Array<T>{return arrayRemoveAt(xs,i).rest;}
function RestChanged<T>(xs:Array<T>,value:T):Array<T>{const item=arrayPop(xs);return arrayWrite(item.rest,0,value).value;}
function LiteralPop():{ok:boolean,value:string,rest:Array<string>}{return arrayPop(["owned\0🐱-012345678901234567890",""]);}
function LiteralShift():{ok:boolean,value:int64,rest:Array<int64>}{return arrayShift([]);}
function LiteralRemove():{ok:boolean,value:boolean,rest:Array<boolean>}{return arrayRemoveAt([true,false],uint8(1));}
`)
	for _, f := range collectionFixtures() {
		for _, op := range []string{"Pop", "Shift"} {
			fmt.Fprintf(&out, "function %s%s(xs:Array<%s>):{ok:boolean,value:%s,rest:Array<%s>}{return array%s(xs);}\n", op, f.name, f.name, f.name, f.name, op)
		}
		for _, index := range extractIndexTypes {
			fmt.Fprintf(&out, "function Remove%s%s(xs:Array<%s>,i:uint64):{ok:boolean,value:%s,rest:Array<%s>}{return arrayRemoveAt(xs,%s(i));}\n", f.name, index, f.name, f.name, f.name, index)
		}
	}
	return out.String()
}

type extractInput struct {
	seed  uint64
	n     uint32
	index uint64
}

func extractInputs() []extractInput {
	seeds := []uint64{0, 1, 1 << 63, ^uint64(0), 0x7fc01234, 0xff800000, 0x7ff8000000001234, 0xfff0000000000000}
	indices := []uint64{0, 1, 4, 5, 6, ^uint64(0), 1 << 7, 1 << 8, 1 << 15, 1 << 31, 1 << 63, 1<<63 - 1}
	seen := map[extractInput]bool{}
	var rows []extractInput
	add := func(row extractInput) {
		if !seen[row] {
			seen[row] = true
			rows = append(rows, row)
		}
	}
	for _, seed := range seeds {
		for n := uint32(0); n <= 5; n++ {
			for _, index := range indices {
				add(extractInput{seed, n, index})
			}
		}
	}
	rng := rand.New(rand.NewSource(617284))
	for len(rows) < 1024 {
		index := rng.Uint64()
		if len(rows)%2 == 0 {
			index = uint64(rng.Intn(9))
		}
		add(extractInput{rng.Uint64(), uint32(rng.Intn(6)), index})
	}
	return rows
}

func extractPosition(typ string, raw uint64, length int) int {
	var signed int64
	var unsigned uint64
	switch typ {
	case "int8":
		signed = int64(int8(raw))
	case "int16":
		signed = int64(int16(raw))
	case "int32":
		signed = int64(int32(raw))
	case "int64":
		signed = int64(raw)
	case "uint8":
		unsigned = uint64(uint8(raw))
	case "uint16":
		unsigned = uint64(uint16(raw))
	case "uint32":
		unsigned = uint64(uint32(raw))
	case "uint64":
		unsigned = raw
	default:
		panic("unsupported extraction index oracle")
	}
	if strings.HasPrefix(typ, "int") {
		if signed < 0 || signed >= int64(length) {
			return -1
		}
		return int(signed)
	}
	if unsigned >= uint64(length) {
		return -1
	}
	return int(unsigned)
}

// Copying models value arrays; the result never shares writable Go backing
// storage with its input. Missing values keep the element's ordinary zero.
func extractReference(values []collectionValue, position int, zero collectionValue) (bool, collectionValue, []collectionValue) {
	rest := handwrittenGenericCopy(values)
	if position < 0 || position >= len(values) {
		return false, zero, rest
	}
	value := values[position]
	rest = append(handwrittenGenericCopy(values[:position]), values[position+1:]...)
	return true, value, rest
}

func extractZero(f collectionFixture) collectionValue {
	if f.name == "string" {
		return collectionToken("")
	}
	return f.values(0)[0]
}

func writeExtract(out *strings.Builder, values []collectionValue, position int, zero collectionValue) []collectionValue {
	ok, value, rest := extractReference(values, position, zero)
	fmt.Fprintf(out, "%d %s ", boolDigit(ok), value.token)
	writeCollection(out, rest)
	return rest
}

func dynamicExtractExpected(row extractInput) string {
	var out strings.Builder
	for _, f := range collectionFixtures() {
		values := f.values(row.seed)[:int(row.n)]
		zero := extractZero(f)
		pop := writeExtract(&out, values, len(values)-1, zero)
		shift := writeExtract(&out, values, 0, zero)
		for _, index := range extractIndexTypes {
			writeExtract(&out, values, extractPosition(index, row.index, len(values)), zero)
		}
		_, _, removed := extractReference(values, extractPosition("int64", row.index, len(values)), zero)
		changed := handwrittenGenericCopy(pop)
		if len(changed) > 0 {
			changed[0] = f.find(row.seed, true)
		}
		for _, xs := range [][]collectionValue{pop, shift, removed, changed, values} {
			writeCollection(&out, xs)
		}
	}
	out.WriteByte('\n')
	return out.String()
}
