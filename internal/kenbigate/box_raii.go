package kenbigate

// The selected checker must analyze the destructor of a declared RAII
// owner, not just assume that declaring the type discharges the resource.
const boxRAIIControl = `
class KenbiGateIncompleteOwner {
  char* payload;
public:
  KenbiGateIncompleteOwner() noexcept;
  ~KenbiGateIncompleteOwner() noexcept;
};
// @raii(KenbiGateIncompleteOwner)
KenbiGateIncompleteOwner::KenbiGateIncompleteOwner() noexcept {
  // @mem gate_raii_payload { free: free, owner: payload }
  payload = (char*)malloc(8);
}
KenbiGateIncompleteOwner::~KenbiGateIncompleteOwner() noexcept {}
`
