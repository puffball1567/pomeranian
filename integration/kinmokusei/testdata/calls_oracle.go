package main

// Handwritten native Go: no AST/KIR interpreter and no scalar stand-in for a
// void return. Failure cases also ensure call statements are not discarded.
func Empty()         {}
func Guard(n uint32) { probe := uint32(1) / n; _ = probe }
func Early(flag bool) {
	if flag {
		return
	}
	Guard(0)
}
func Tail(n uint32) { Guard(n) }
func Recursive(n uint32) {
	if n == 0 {
		return
	}
	Guard(n)
	Recursive(n - 1)
}
func Both(flag bool) {
	if flag {
		return
	} else {
		return
	}
}
func Explicit()         { return }
func Echo[T any](n T) T { return n }
func ExitLoop(n uint32) {
	for i := uint32(0); i < n; Guard(0) {
		return
	}
}
func Loop(n uint32) {
	i := uint32(0)
	for i < n {
		i++
		Guard(i)
	}
}
func Gate(flag bool) {
	if flag {
		Early(true)
		return
	}
	Empty()
}
func Evaluate(value int64, mode uint32) int64 {
	n, i := (uint32(value)&7)+1, uint32(0)
	switch mode {
	case 0:
		Empty()
		return value
	case 1:
		Early(true)
		return value ^ 1
	case 2:
		Recursive(n)
		return value + int64(n)
	case 3:
		for Guard(1); i < n; Guard(1) {
			i++
			if i == 2 {
				continue
			}
		}
		return value ^ int64(i)
	case 4:
		for Echo(n); i < n; Echo(i) {
			i++
		}
		return value + int64(i)
	case 5:
		for Empty(); i < n; Guard(1) {
			i++
			j := uint32(0)
			for j < 3 {
				j++
				if j == 2 {
					continue
				}
				Guard(j)
			}
			if i == 2 {
				continue
			}
		}
		return value ^ int64(i)
	case 6:
		for Guard(1); i < n; Guard(0) {
			break
		}
		return value
	case 7:
		ExitLoop(n)
		return value
	case 8:
		Both(value < 0)
		return value
	case 9:
		Echo(int8(value))
		Echo(int16(value))
		Echo(int32(value))
		Echo(value)
		Echo(uint8(value))
		Echo(uint16(value))
		Echo(uint32(value))
		Echo(uint64(value))
		Echo(value < 0)
		return value
	case 10:
		Loop(n)
		return value
	case 11:
		for Early(true); false; Guard(0) {
			Guard(0)
		}
		return value
	case 12:
		for Early(true); i < n; Early(true) {
			i++
			{
				if i == 2 {
					continue
				}
			}
		}
		return value ^ int64(i)
	case 13:
		for Echo(uint32(1)); i < n; Empty() {
			i++
			Recursive(i)
		}
		return value + int64(i)
	case 14:
		Explicit()
		return value
	default:
		Gate(value < 0)
		return value
	}
}
func Fail(mode uint32) uint32 {
	switch mode {
	case 0:
		Guard(0)
	case 1:
		for Guard(0); false; Empty() {
		}
	case 2:
		for i := uint32(0); i < 1; Guard(0) {
			i++
			continue
		}
	case 3:
		Tail(0)
	}
	return 7
}
func result() int64 { return Evaluate(7, 3) }
