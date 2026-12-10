package koichirogate

// A typed allocation carrying a resource declaration still needs an owner.
// This negative case is only passed to Koichiro, before native compilation.
const boxMemControl = `
#include <new>

int gateMissingBoxOwner() noexcept {
  // @mem gate_box_allocation { free: delete, owner: gateRawBox }
  int* gateRawBox = new (std::nothrow) int(42);
  return gateRawBox ? *gateRawBox : 0;
}
`
