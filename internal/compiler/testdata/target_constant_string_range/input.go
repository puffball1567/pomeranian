package targetconstantstringrange

func Constant() int32 {
	var count int32
	for range "Aé界" {
		count++
	}
	return count
}
