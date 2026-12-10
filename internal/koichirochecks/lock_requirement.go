package koichirochecks

// LockRequirement identifies a private helper and the lock expected on entry.
type LockRequirement struct {
	Helper string
	Lock   string
}

func (requirement LockRequirement) Directive() string {
	return "/* @requires_lock(" + requirement.Lock + ") */"
}
