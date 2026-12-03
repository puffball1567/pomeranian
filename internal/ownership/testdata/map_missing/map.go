package mapmissing

type Index struct {
	Values map[int32]uint32
}

func Snapshot(values map[int32]uint32) map[int32]uint32 {
	return values
}
