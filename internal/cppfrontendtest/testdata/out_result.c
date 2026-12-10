// @koichiro
#include "out_result.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
static uint64_t calls;
void c_out_reset(void) { calls = 0; }
uint64_t c_out_calls(void) { return calls; }
void c_out_next(uint64_t* output) { *output = ++calls; }
#define KIR_OUT_IMPL(T, suffix) \
  void c_out_##suffix(T value, T* output) { ++calls; *output = value; } \
  void c_buffer_##suffix(T value, T* output, size_t count) { \
    ++calls; for (size_t i = 0; i < count; ++i) output[i] = value; \
  }
KIR_OUT_IMPL(int8_t, i8)
KIR_OUT_IMPL(int16_t, i16)
KIR_OUT_IMPL(int32_t, i32)
KIR_OUT_IMPL(int64_t, i64)
KIR_OUT_IMPL(uint8_t, u8)
KIR_OUT_IMPL(uint16_t, u16)
KIR_OUT_IMPL(uint32_t, u32)
KIR_OUT_IMPL(uint64_t, u64)
#undef KIR_OUT_IMPL
void c_out_zero(uint64_t* output) { ++calls; (void)output; }
void c_out_partial(uint64_t value, uint64_t* output, size_t count) {
  ++calls;
  if (count != 0) output[count - 1] = value;
}
void c_out_mix(const uint8_t* input, size_t count, uint8_t* output, size_t capacity) {
  ++calls;
  for (size_t i = 0; i < count && i < capacity; ++i) output[i] = input[count - 1 - i];
}
