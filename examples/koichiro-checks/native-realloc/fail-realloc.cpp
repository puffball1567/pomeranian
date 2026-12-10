// @koichiro file
// @spatial file
// @initcheck file
#include <cstddef>

// The verification binary uses the linker's realloc wrapper to exercise
// allocation failure while leaving ownership of the input with the caller.
extern "C" void* __wrap_realloc(void*, std::size_t) {
  return nullptr;
}
