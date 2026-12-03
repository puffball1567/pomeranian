package kir

// Synchronized channels are copied capabilities; all other worker values are
// concrete scalar/array/record data with no embedded lifetime-bearing handle.
func taskWorkerValue(t Type) bool { return taskData(t) || isChannel(t) }
