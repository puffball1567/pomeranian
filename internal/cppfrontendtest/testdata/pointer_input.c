// @koichiro
#include "pointer_input.h"
#include <stddef.h>
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
static uint64_t calls;
#define KIR_POINTER_INPUT_IMPL(T, suffix) \
 T c_input_read_##suffix(const T* value) { ++calls; return value ? *value : (T)7; } \
 const T* c_input_echo_##suffix(const T* value) { ++calls; return value; } \
 uint64_t c_input_sum_##suffix(const T* value) { \
   ++calls; uint64_t sum = 0; \
   for (size_t i = 0; i < 3; ++i) sum += (uint64_t)value[i]; \
   return sum; \
 } \
 void c_input_out_##suffix(T* output, const T* value) { ++calls; *output = value ? *value : (T)7; }
KIR_POINTER_INPUT_IMPL(int8_t, i8)
KIR_POINTER_INPUT_IMPL(int16_t, i16)
KIR_POINTER_INPUT_IMPL(int32_t, i32)
KIR_POINTER_INPUT_IMPL(int64_t, i64)
KIR_POINTER_INPUT_IMPL(uint8_t, u8)
KIR_POINTER_INPUT_IMPL(uint16_t, u16)
KIR_POINTER_INPUT_IMPL(uint32_t, u32)
KIR_POINTER_INPUT_IMPL(uint64_t, u64)
#undef KIR_POINTER_INPUT_IMPL
uint64_t c_input_large(const uint8_t* value) {
  ++calls; uint64_t sum = 0;
  for (size_t i = 0; i < 4096; ++i) sum += value[i];
  return sum;
}
uint64_t c_input_empty(const uint8_t* value) { ++calls; return value == NULL ? 0 : 1; }
void c_input_reset(void) { calls = 0; }
uint64_t c_input_count(void) { return calls; }
