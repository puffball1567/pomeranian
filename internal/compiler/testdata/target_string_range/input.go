package targetstringrange

func Dynamic(value string) int32 {
	var count int32
	for range value {
		count++
	}
	return count
}
