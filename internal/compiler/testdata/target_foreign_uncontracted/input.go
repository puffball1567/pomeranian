package targetforeignuncontracted

type Resource struct {
	Value int32
}

func Foreign(resource *Resource)

func Result() int32 {
	resource := new(Resource)
	resource.Value = int32(7)
	Foreign(resource)
	return resource.Value
}
