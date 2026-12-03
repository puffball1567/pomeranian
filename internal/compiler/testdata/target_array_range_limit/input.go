package targetarrayrangelimit

func TooMany(values [11]byte) uint32 {
	var count uint32
	for range values {
		count++
	}
	return count
}
