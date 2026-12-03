package rejectfreestandingruntime

var packageState uint32 = 1

type Box struct {
	Value uint32
}

func (box Box) Read() uint32 {
	return box.Value
}

func Result() uint32 {
	values := [2]uint32{8, 4}
	index := uint32(0)
	message := "runtime"
	return values[index]/uint32(len(message)) + packageState
}
