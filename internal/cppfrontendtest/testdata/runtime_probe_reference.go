package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func evaluateInteger(n int64, x uint64) uint64 {
	var sum uint64
	for i := int64(0); i < n; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x&7 == 0 {
			sum += x * 3
		} else {
			sum ^= x + uint64(i)
		}
	}
	return sum ^ x
}

type packet struct {
	data string
	size uint64
	rows [4]uint64
}

func newPacket(s string, x uint64) packet {
	adjusted := x + 17
	suffix := "!"
	if x&1 != 0 {
		suffix = "??"
	}
	data := s + suffix
	size := uint64(len(data))
	return packet{data, size, [4]uint64{x, size, adjusted, size ^ x}}
}

func evaluateText(n int64, x uint64, s string) uint64 {
	var sum uint64
	for i := int64(0); i < n; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		p := newPacket(s, x)
		copy := p
		copy.data += "?"
		copy.rows[0] ^= x
		index, slot := x%p.size, x&3
		sum += uint64(p.data[index]) + uint64(copy.data[len(copy.data)-1]) + p.size + uint64(len(copy.data)) + p.rows[slot] + copy.rows[0]
	}
	return sum ^ x
}

func main() {
	if len(os.Args) != 5 {
		os.Exit(1)
	}
	n, err := strconv.ParseInt(os.Args[2], 10, 64)
	if err != nil {
		panic(err)
	}
	seed, err := strconv.ParseUint(os.Args[3], 10, 64)
	if err != nil {
		panic(err)
	}
	length, err := strconv.Atoi(os.Args[4])
	if err != nil {
		panic(err)
	}
	bytes := make([]byte, length)
	for i := range bytes {
		bytes[i] = byte('a' + i%26)
	}
	text := string(bytes)
	integer := os.Args[1] == "integer"
	start := time.Now()
	var result uint64
	if integer {
		result = evaluateInteger(n, seed)
	} else {
		result = evaluateText(n, seed, text)
	}
	fmt.Printf("%d %d\n", result, time.Since(start).Nanoseconds())
}
