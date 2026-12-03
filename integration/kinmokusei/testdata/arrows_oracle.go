package main

func twice(v int64) int64          { return v * 2 }
func card(props [2]int64) [2]int64 { return [2]int64{twice(props[0]), props[1] + 1} }
func Evaluate(x int64, mode uint32) int64 {
	switch mode {
	case 0:
		return twice(x)
	case 1:
		view := card([2]int64{x, x ^ 85})
		return view[0] ^ view[1]
	case 2:
		local := func(v int64) int64 {
			if v < 0 {
				return -v
			}
			return v
		}
		return local(x)
	case 3:
		local := func(v int64) int64 { return v + 3 }
		return local(x)
	case 4:
		local := func(v int64) int64 { inner := func(n int64) int64 { return n * 3 }; return inner(v) + 1 }
		return local(x)
	case 5:
		ignore := func(v int64) { local := func(n int64) int64 { return n + 1 }; local(v) }
		ignore(x)
		return x ^ 85
	case 6:
		toggle := func(v bool) bool { return !v }
		if toggle(x == 0) {
			return x
		}
		return 7
	case 7:
		transform := func(a [2][2]int64) [2][2]int64 { a[1][0]++; return a }
		a := [2][2]int64{{x, 1}, {x, 2}}
		b := transform(a)
		return a[1][0] ^ b[1][0]
	case 8:
		var total int64
		for i := int64(0); i < 3; i++ {
			local := func(v int64) int64 { return v + 1 }
			total += local(x + i)
		}
		return total
	case 9:
		twice := func(v int64) int64 { return v + 9 }
		return twice(x)
	case 10:
		narrow := func(v int8) int8 { return v * 3 }
		return int64(narrow(int8(x)))
	default:
		high := func(v uint64) uint64 { return v >> 63 }
		return int64(high(uint64(x)))
	}
}
func result() int64 { return Evaluate(7, 1) }
