package kir

func synchronizedCapability(t Type) bool { return isChannel(t) || isSharedAtomic(t) }

// Synchronized handles are copied capabilities; all other worker values are
// concrete scalar/array/record data with no embedded lifetime-bearing handle.
func taskWorkerValue(t Type) bool { return taskData(t) || synchronizedCapability(t) }
