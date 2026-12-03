package missing

type Parent struct {
	Child *Child
}

type Child struct {
	Value int32
}

func Escape(parent *Parent) *Child {
	return parent.Child
}
