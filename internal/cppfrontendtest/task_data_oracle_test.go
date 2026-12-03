package cppfrontendtest

import (
	"fmt"
	"math"
	"strings"
)

type taskDataInput struct {
	x, y uint64
	a, b uint32
}

func taskDataInputs() []taskDataInput {
	v := floatingConcurrencyInputs()
	var rows []taskDataInput
	for _, c := range v[:48] {
		rows = append(rows, taskDataInput{c.wide, c.other, c.narrow, c.other32})
	}
	for _, c := range v[len(v)-16:] {
		rows = append(rows, taskDataInput{c.wide, c.other, c.narrow, c.other32})
	}
	return rows
}

type taskDataHeader struct {
	active   bool
	sequence uint64
}
type taskDataPacket[T any] struct {
	samples [3]T
	header  taskDataHeader
}

func taskDataModel[T any](a, b T, x, y uint64, word func(T) uint64) []uint64 {
	var zero T
	rotate := func(v [3]T) [3]T { return [3]T{v[1], v[2], v[0]} }
	process := func(p taskDataPacket[T]) taskDataPacket[T] {
		p.samples = rotate(p.samples)
		p.header.sequence++
		p.header.active = !p.header.active
		return p
	}
	input := [3]T{a, b, zero}
	job := floatingStart(rotate, input)
	alias := job
	input[0] = b
	first := floatingJoin(job)
	again := floatingJoin(alias)
	job = nil
	retained := floatingJoin(alias)
	changed := floatingJoin(alias)
	changed[0] = a
	isolated := floatingJoin(alias)
	p := taskDataPacket[T]{[3]T{a, b, zero}, taskDataHeader{true, x}}
	recordJob := floatingStart(process, p)
	p.header.sequence = y
	p.samples[1] = a
	result := floatingJoin(recordJob)
	repeated := floatingJoin(recordJob)
	replacement := floatingStart(process, p)
	original := floatingJoin(recordJob)
	fresh := floatingJoin(replacement)
	selected := recordJob
	if x&1 != 0 {
		selected = replacement
	}
	chosen := floatingJoin(selected)
	var empty *floatingFuture[taskDataPacket[T]]
	absent := floatingJoin(empty)
	var emptyArray *floatingFuture[[3]T]
	noArray := floatingJoin(emptyArray)
	flag := uint64(0)
	if result.header.active {
		flag = 1
	}
	return []uint64{1, word(first[0]), word(first[1]), word(first[2]), word(again[2]), word(retained[0]), word(isolated[0]), 1, flag, result.header.sequence, word(result.samples[0]), word(result.samples[1]), word(result.samples[2]), word(repeated.samples[0]), original.header.sequence, fresh.header.sequence, word(fresh.samples[0]), chosen.header.sequence, 0, 0, absent.header.sequence, word(absent.samples[0]), word(absent.samples[1]), word(absent.samples[2]), 0, word(noArray[0]), word(noArray[1]), word(noArray[2]), uint64(len(noArray)), word(input[0]), p.header.sequence, word(changed[0])}
}
func taskDataExpected(c taskDataInput) [][]uint64 {
	x, y := c.x, c.y
	return [][]uint64{
		taskDataModel(int8(x), int8(y), x, y, func(v int8) uint64 { return uint64(v) }), taskDataModel(int16(x), int16(y), x, y, func(v int16) uint64 { return uint64(v) }), taskDataModel(int32(x), int32(y), x, y, func(v int32) uint64 { return uint64(v) }), taskDataModel(int64(x), int64(y), x, y, func(v int64) uint64 { return uint64(v) }),
		taskDataModel(uint8(x), uint8(y), x, y, func(v uint8) uint64 { return uint64(v) }), taskDataModel(uint16(x), uint16(y), x, y, func(v uint16) uint64 { return uint64(v) }), taskDataModel(uint32(x), uint32(y), x, y, func(v uint32) uint64 { return uint64(v) }), taskDataModel(x, y, x, y, func(v uint64) uint64 { return v }),
		taskDataModel(x&1 != 0, y&1 != 0, x, y, func(v bool) uint64 {
			if v {
				return 1
			}
			return 0
		}),
		taskDataModel(math.Float32frombits(c.a), math.Float32frombits(c.b), uint64(c.a), uint64(c.b), func(v float32) uint64 { return uint64(math.Float32bits(v)) }),
		taskDataModel(math.Float64frombits(x), math.Float64frombits(y), x, y, math.Float64bits),
	}
}
func taskDataVectors() (string, string) {
	var input, want strings.Builder
	for _, c := range taskDataInputs() {
		fmt.Fprintln(&input, c.x, c.y, c.a, c.b)
		rows := taskDataExpected(c)
		if len(rows) != 11 {
			panic("task data families")
		}
		for _, row := range rows {
			if len(row) != 32 {
				panic("task data observations")
			}
			for _, v := range row {
				fmt.Fprint(&want, v, " ")
			}
		}
		fmt.Fprintln(&want, 0)
	}
	return input.String(), want.String()
}
