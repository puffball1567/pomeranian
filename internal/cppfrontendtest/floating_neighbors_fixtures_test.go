package cppfrontendtest

import (
	"math"
	"math/rand"
)

func floatingNeighborFiles() map[string]string {
	return map[string]string{
		"numbers.kirsrc": `export function Neighbor<T extends floating>(a:T,b:T):[4]T{return [copySign(a,b),nextAfter(a,b),nextUp(a),nextDown(a)];}`,
		"main.kirsrc": `import {Neighbor} from "./numbers.kirsrc";
function Wide(a:float64,b:float64):{direct:[4]float64,generic:[4]float64}{return {direct:[copySign(a,b),nextAfter(a,b),nextUp(a),nextDown(a)],generic:Neighbor(a,b)};}
function Narrow(a:float32,b:float32):{direct:[4]float32,generic:[4]float32}{return {direct:[copySign(a,b),nextAfter(a,b),nextUp(a),nextDown(a)],generic:Neighbor(a,b)};}
function result():int64{return 0;}`,
	}
}

func floatingNeighborInputs() []floatingMathInput {
	var rows []floatingMathInput
	explicit := floatingClassificationInputs()[:16]
	for _, a := range explicit {
		for _, b := range explicit {
			rows = append(rows, floatingMathInput{a.wide, b.wide, a.narrow, b.narrow})
		}
	}
	// Probe both signs and both neighbors of every exponent transition. The
	// all-ones exponent includes the finite/infinite boundary and NaN encodings.
	for exponent := uint64(0); exponent < 2048; exponent++ {
		for _, sign := range []uint64{0, 1 << 63} {
			for _, offset := range []int64{-1, 0, 1} {
				base := exponent << 52
				if base == 0 && offset < 0 {
					continue
				}
				a := uint64(int64(base)+offset) | sign
				c := uint32((exponent%256)<<23) | uint32(sign>>32)
				if c&0x7fffffff != 0 || offset >= 0 {
					c = uint32(int64(c) + offset)
				}
				rows = append(rows, floatingMathInput{a, a ^ (1 << 63), c, c ^ (1 << 31)})
			}
		}
	}
	rng := rand.New(rand.NewSource(617003))
	for i := 0; i < 4096; i++ {
		rows = append(rows, floatingMathInput{rng.Uint64(), rng.Uint64(), rng.Uint32(), rng.Uint32()})
	}
	return rows
}

func handwrittenFloatingNeighbors64(a, b float64) []float64 {
	return []float64{math.Copysign(a, b), handwrittenNextAfter64(a, b), math.Nextafter(a, math.Inf(1)), math.Nextafter(a, math.Inf(-1))}
}
func handwrittenFloatingNeighbors32(a, b float32) []float32 {
	signed := math.Float32frombits(math.Float32bits(a)&0x7fffffff | math.Float32bits(b)&0x80000000)
	return []float32{signed, handwrittenNextAfter32(a, b), math.Nextafter32(a, float32(math.Inf(1))), math.Nextafter32(a, float32(math.Inf(-1)))}
}

// C++ nextafter returns the target when the arguments compare equal. Go's
// math.Nextafter instead returns its first argument, which differs for zeros
// with opposite signs. Implement the documented C++ contract explicitly.
func handwrittenNextAfter64(a, b float64) float64 {
	if a == b {
		return b
	}
	return math.Nextafter(a, b)
}
func handwrittenNextAfter32(a, b float32) float32 {
	if a == b {
		return b
	}
	return math.Nextafter32(a, b)
}
