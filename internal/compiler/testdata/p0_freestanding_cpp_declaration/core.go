package cppdeclaration

// Handwritten Go oracle: execute this source independently of either emitter.
func Evaluate(x uint64, path uint32) uint64 {
	if path == 0 {
		var a, b = x, x + 1
		a, b = b, a
		return a ^ (b << 1)
	} else if path == 1 {
		var (
			a, b uint64
			c, d = x, ^x
			e    = c + d
		)
		a, b = c, d
		return a ^ b ^ e
	} else if path == 2 {
		{
			var x, y = x + 1, x
			if x == 1 {
				return y
			}
		}
		return x
	} else if path == 3 {
		var (
			p, q = x == 0, x > 127
			r, s bool
		)
		r, s = q, p
		if r {
			return 7
		}
		if s {
			return 11
		}
		return 13
	} else if path == 4 {
		var (
			a, b = int8(x), int8(x >> 8)
			c, d = int16(x), int16(x >> 16)
			e, f = int32(x), int32(x >> 32)
			g, h = int64(x), int64(^x)
		)
		return uint64(a) ^ uint64(b) ^ uint64(c) ^ uint64(d) ^ uint64(e) ^ uint64(f) ^ uint64(g) ^ uint64(h)
	} else if path == 5 {
		var (
			a, b uint8  = 255, uint8(x)
			c, d uint16 = 65535, uint16(x >> 8)
			e, f uint32 = 4294967295, uint32(x >> 16)
			g, h uint64 = 18446744073709551615, x
		)
		return uint64(a) ^ uint64(b) ^ uint64(c) ^ uint64(d) ^ uint64(e) ^ uint64(f) ^ g ^ h
	} else if path == 6 {
		var _, a, b = Probe(x), x + 1, x
		var _ = Probe(a)
		return a ^ (b << 1)
	} else if path == 7 {
		var _ uint64
		var ()
		var a, b uint64
		return a + b + x
	} else if path == 8 {
		var (
			x, y = x + 1, x
			z    = x + y
		)
		return z ^ y
	}
	var a, b uint64 = 0, x
	return a + b
}

func Probe(x uint64) uint64            { return x + 1 }
func FailBlank(x int32, y int32) int32 { var _ = x / y; return x }
func FailGroup(x int32, y int32) int32 {
	var (
		a    = x + 1
		_, b = x / y, a
	)
	return b
}
func Result() uint64 { return Evaluate(19, 0) }
