package kir

// Clang and GCC can lower trivial aggregate initialization and copies to
// library calls, even in freestanding mode. Bind those calls to local ELF
// symbols so the object can link without libc or interposing on other objects.
const cppFreestandingAggregateMemory = `
#if defined(__ELF__) && defined(__STDC_HOSTED__) && !__STDC_HOSTED__
#include <cstddef>

// Volatile byte stores prevent the compiler from replacing the fallback loops
// with calls to the same routines. Both symbols have object-local linkage.
static void* kir_freestanding_memset(volatile unsigned char*, int, std::size_t) noexcept __asm__("memset");
// @counted_by(destination: count)
[[gnu::used]] static void* kir_freestanding_memset(volatile unsigned char* destination, int value, std::size_t count) noexcept {
  for (std::size_t i = 0; i < count; ++i) {
    destination[i] = static_cast<unsigned char>(value);
  }
  return const_cast<unsigned char*>(destination);
}

static void* kir_freestanding_memcpy(volatile unsigned char*, const unsigned char*, std::size_t) noexcept __asm__("memcpy");
// @counted_by(destination: count)
// @counted_by(source: count)
[[gnu::used]] static void* kir_freestanding_memcpy(volatile unsigned char* destination, const unsigned char* source, std::size_t count) noexcept {
  for (std::size_t i = 0; i < count; ++i) {
    destination[i] = source[i];
  }
  return const_cast<unsigned char*>(destination);
}
#endif
`
