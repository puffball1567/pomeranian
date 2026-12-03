package targetstringslice

func Slice(source string, low int32, high int32) string {
	return source[low:high]
}
