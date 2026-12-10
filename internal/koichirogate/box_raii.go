package koichirogate

// The selected checker must analyze the destructor of a declared RAII
// owner, not just assume that declaring the type discharges the resource.
const boxRAIIControl = `
class KoichiroGateIncompleteOwner {
  char* payload;
public:
  KoichiroGateIncompleteOwner() noexcept;
  ~KoichiroGateIncompleteOwner() noexcept;
};
// @raii(KoichiroGateIncompleteOwner)
KoichiroGateIncompleteOwner::KoichiroGateIncompleteOwner() noexcept {
  // @mem gate_raii_payload { free: free, owner: payload }
  payload = (char*)malloc(8);
}
KoichiroGateIncompleteOwner::~KoichiroGateIncompleteOwner() noexcept {}
`
