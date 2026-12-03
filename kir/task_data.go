package kir

// Task data is a recursively copied, concrete value tree. Handles, owners,
// references, dynamic containers and symbolic payloads never enter this tree.
// Channel arguments remain a separate synchronized capability, not task data.
func taskData(t Type) bool {
	if taskScalar(t) {
		return true
	}
	if _, element, ok := ArrayInfo(t); ok {
		return taskData(element)
	}
	if fields, ok := RecordInfo(t); ok {
		for _, field := range fields {
			if !taskData(field.Type) {
				return false
			}
		}
		return true
	}
	return false
}
