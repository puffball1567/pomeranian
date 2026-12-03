package left

type hidden struct{}

func (hidden) value() int32 {
	return int32(20)
}

func Value() int32 {
	var item hidden
	return item.value()
}
