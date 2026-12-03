package cppfrontendtest

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

func TestCPPFrontendConstantByteOrderDifferential(t *testing.T) {
	var cases []aggregateConstantCase
	for _, width := range []uint{8, 16, 32, 64} {
		for _, signed := range []bool{false, true} {
			typ := fmt.Sprintf("uint%d", width)
			if signed {
				typ = fmt.Sprintf("int%d", width)
			}
			mask := ^uint64(0)
			if width < 64 {
				mask = (uint64(1) << width) - 1
			}
			for _, bits := range []uint64{0, mask, uint64(1) << (width - 1), 0x0123456789abcdef & mask} {
				value := strconv.FormatUint(bits, 10)
				if signed {
					value = strconv.FormatInt(int64(bits<<(64-width))>>(64-width), 10)
				}
				for _, order := range []string{"LE", "BE"} {
					var all [8]byte
					var bytes []byte
					if order == "LE" {
						binary.LittleEndian.PutUint64(all[:], bits)
						bytes = all[:width/8]
					} else {
						binary.BigEndian.PutUint64(all[:], bits)
						bytes = all[8-width/8:]
					}
					var inspect, values, literals []string
					for i, b := range bytes {
						inspect = append(inspect, fmt.Sprintf("${$V[%d]}", i))
						values = append(values, strconv.Itoa(int(b)))
						literals = append(literals, fmt.Sprintf("uint8(%d)", b))
					}
					cases = append(cases, aggregateConstantCase{fmt.Sprintf("[%d]uint8", width/8), fmt.Sprintf("toBytes%s(%s(%s))", order, typ, value), "§" + strings.Join(inspect, ",") + "§", strings.Join(values, ",")})
					cases = append(cases, aggregateConstantCase{typ, fmt.Sprintf("fromBytes%s<%s>([%s])", order, typ, strings.Join(literals, ",")), "§${$V}§", value})
				}
			}
		}
	}
	checkAggregateConstantCases(t, cases)
}

func TestCPPFrontendConstantStringBytesDifferential(t *testing.T) {
	var all strings.Builder
	for i := 0; i < 256; i++ {
		all.WriteByte(byte(i))
	}
	var cases []aggregateConstantCase
	for _, input := range []string{"", "\x00", "\xff\x80\x00abc", "日本語", all.String()} {
		var literal strings.Builder
		literal.WriteByte('"')
		for i := 0; i < len(input); i++ {
			fmt.Fprintf(&literal, "\\x%02x", input[i])
		}
		literal.WriteByte('"')
		quoted := literal.String()
		array := fmt.Sprintf("stringToBytes<%d>(%s)", len(input), quoted)
		cases = append(cases, aggregateConstantCase{fmt.Sprintf("[%d]uint8", len(input)), array, "§${stringFromBytes($V)}§", input})
		cases = append(cases, aggregateConstantCase{"string", "stringFromBytes(" + array + ")", "§${$V}§", input})
		// Keep explicit literals within the parser's expression-node budget.
		// The conversions above still exercise the complete 256-byte value.
		for start := 0; start < len(input); start += 32 {
			part := input[start:min(start+32, len(input))]
			var literals []string
			for i := 0; i < len(part); i++ {
				literals = append(literals, fmt.Sprintf("uint8(%d)", part[i]))
			}
			cases = append(cases, aggregateConstantCase{"string", "stringFromBytes([" + strings.Join(literals, ",") + "])", "§${$V}§", part})
		}
	}
	checkAggregateConstantCases(t, cases)
}
