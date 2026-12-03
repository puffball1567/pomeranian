package right

type hidden struct{}

func (hidden) value() int32 {
	return int32(22)
}

func Value() int32 {
	var item hidden
	return item.value()
}
