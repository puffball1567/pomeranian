package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

func channelDataModel[T any](a, b T, x, y uint64, word func(T) uint64) []uint64 {
	type packet struct {
		samples  [3]T
		sequence uint64
	}
	c := make(chan packet, 1+x%2)
	done := make(chan [3]packet, 1)
	go func() {
		var rows [3]packet
		i := 0
		for p := range c {
			rows[i] = p
			i++
		}
		done <- rows
	}()
	var zero T
	p := packet{[3]T{a, b, zero}, x}
	for i := uint64(0); i < 3; i++ {
		p.samples[0] = a
		p.sequence = x + i
		c <- p
		p.samples[0] = b
		p.sequence = y
	}
	close(c)
	rows := <-done
	changed := rows
	changed[0].samples[0] = b
	arrays := make(chan [2]T, 2)
	input := [2]T{a, b}
	arrays <- input
	input = [2]T{b, a}
	arrays <- input
	close(arrays)
	first, second := <-arrays, <-arrays
	_, ok := <-arrays
	if ok {
		panic("closed Go channel not drained")
	}
	out := []uint64{3, 1, 0, 0, 1, 3, 1, 1}
	for _, row := range rows {
		out = append(out, row.sequence, word(row.samples[0]), word(row.samples[1]), word(row.samples[2]))
	}
	return append(out, word(rows[0].samples[0]), word(changed[0].samples[0]), word(first[0]), word(first[1]), word(second[0]), word(second[1]), 0, 0, 0, word(zero), word(zero), p.sequence)
}

func channelDataExpected(c taskDataInput) [][]uint64 {
	x, y := c.x, c.y
	return [][]uint64{
		channelDataModel(int8(x), int8(y), x, y, func(v int8) uint64 { return uint64(v) }),
		channelDataModel(int16(x), int16(y), x, y, func(v int16) uint64 { return uint64(v) }),
		channelDataModel(int32(x), int32(y), x, y, func(v int32) uint64 { return uint64(v) }),
		channelDataModel(int64(x), int64(y), x, y, func(v int64) uint64 { return uint64(v) }),
		channelDataModel(uint8(x), uint8(y), x, y, func(v uint8) uint64 { return uint64(v) }),
		channelDataModel(uint16(x), uint16(y), x, y, func(v uint16) uint64 { return uint64(v) }),
		channelDataModel(uint32(x), uint32(y), x, y, func(v uint32) uint64 { return uint64(v) }),
		channelDataModel(x, y, x, y, func(v uint64) uint64 { return v }),
		channelDataModel(x&1 != 0, y&1 != 0, x, y, func(v bool) uint64 {
			if v {
				return 1
			}
			return 0
		}),
		channelDataModel(math.Float32frombits(c.a), math.Float32frombits(c.b), uint64(c.a), uint64(c.b), func(v float32) uint64 { return uint64(math.Float32bits(v)) }),
		channelDataModel(math.Float64frombits(x), math.Float64frombits(y), x, y, math.Float64bits),
	}
}

func channelDataVectors() (string, string) {
	var input, want strings.Builder
	for _, c := range taskDataInputs() {
		fmt.Fprintln(&input, c.x, c.y, c.a, c.b)
		rows := channelDataExpected(c)
		if len(rows) != 11 {
			panic("channel data families")
		}
		for _, row := range rows {
			if len(row) != 32 {
				panic("channel data observations")
			}
			for _, v := range row {
				fmt.Fprint(&want, v, " ")
			}
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
