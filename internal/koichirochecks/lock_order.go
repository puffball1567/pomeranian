package koichirochecks

// LockOrder describes the expected advisory for a declared order.
type LockOrder struct {
	First  string `json:"first"`
	Second string `json:"second"`
}

func (order LockOrder) Directive() string {
	return "// @lock_order(" + order.First + " < " + order.Second + ")"
}
