package status

type Code int32

const (
	Pending  Code = 10
	Running  Code = 11
	Complete Code = 12
)

func (value Code) Active() bool {
	return value == Pending || value == Running
}

func Next(value Code) Code {
	if value == Pending {
		return Running
	}
	if value == Running {
		return Complete
	}
	return value
}
