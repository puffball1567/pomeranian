// @koichiro
#include "c_import.h"

/* This fixture deliberately requires C11 compilation, not C++ parsing. */
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "uint64_t required");
static uint64_t calls;
void c_reset(void) { calls = 0; }
uint64_t c_calls(void) { return calls; }
uint64_t c_mix(uint64_t a, uint64_t b) { ++calls; return a * 3 + b; }
uint64_t c_bytes(const uint8_t* values, size_t count) {
  ++calls;
  uint64_t sum = 0;
  for (size_t i = 0; i < count; ++i) sum += values[i];
  return sum;
}
uint64_t c_text(const char* values, size_t count) {
  ++calls;
  uint64_t sum = 0;
  for (size_t i = 0; i < count; ++i) sum += (unsigned char)values[i];
  return sum;
}
uint64_t c_string(const char* values) {
  ++calls;
  uint64_t sum = 0;
  for (size_t i = 0; values[i] != 0; ++i) sum += (unsigned char)values[i];
  return sum;
}
