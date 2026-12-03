package rejecttypeswitch

func classify(value any) int32 {
	switch value.(type) {
	case int32:
		return int32(1)
	default:
		return int32(0)
	}
}
