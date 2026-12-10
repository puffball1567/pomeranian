package koichirochecks

// ArenaUse identifies one concrete numeric arena family and the emitted
// direct and lifetime-contracted construction paths that use it.
type ArenaUse struct {
	Payload string
	Direct  bool
	Wrapped bool
}
