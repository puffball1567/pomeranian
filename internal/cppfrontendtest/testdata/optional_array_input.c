// @koichiro
#include "optional_array_input.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
static uint64_t calls, trace;
#define KIR_OPTIONAL_ARRAY_IMPL(T, suffix) \
 uint64_t c_option_sum_##suffix(const T* value) { \
   ++calls; if (!value) return 37; \
   uint64_t sum = 1; for (size_t i = 0; i < 3; ++i) sum += (uint64_t)value[i]; \
   return sum; \
 } \
 uint64_t c_option_counted_##suffix(const T* value, size_t count) { \
   ++calls; if (!value) return count == 0 ? 43 : 999; \
   uint64_t sum = count == 0 ? 17 : 1; \
   for (size_t i = 0; i < count; ++i) sum += (uint64_t)value[i]; \
   return sum; \
 } \
 const T* c_option_echo_##suffix(const T* value) { ++calls; return value; }
KIR_OPTIONAL_ARRAY_IMPL(int8_t, i8)
KIR_OPTIONAL_ARRAY_IMPL(int16_t, i16)
KIR_OPTIONAL_ARRAY_IMPL(int32_t, i32)
KIR_OPTIONAL_ARRAY_IMPL(int64_t, i64)
KIR_OPTIONAL_ARRAY_IMPL(uint8_t, u8)
KIR_OPTIONAL_ARRAY_IMPL(uint16_t, u16)
KIR_OPTIONAL_ARRAY_IMPL(uint32_t, u32)
KIR_OPTIONAL_ARRAY_IMPL(uint64_t, u64)
#undef KIR_OPTIONAL_ARRAY_IMPL
uint64_t c_option_empty(const uint8_t* value) { ++calls; return value ? 17 : 43; }
uint8_t c_option_mark(uint8_t value) { ++calls; trace = trace*10 + value; return value; }
void c_option_reset(void) { calls = 0; trace = 0; }
uint64_t c_option_calls(void) { return calls; }
uint64_t c_option_trace(void) { return trace; }
