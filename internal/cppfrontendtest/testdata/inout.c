// @koichiro
#include "inout.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
static uint64_t calls;
#define KIR_INOUT_IMPL(T, suffix) \
 void c_inout_value_##suffix(T* value, T bias) { \
   ++calls; *value = (T)(*value / (T)2 + bias / (T)2); \
 } \
 void c_inout_buffer_##suffix(T* data, size_t count, T bias) { \
   ++calls; for (size_t i = 0; i < count; ++i) data[i] = (T)(data[i] / (T)2 + bias / (T)2); \
 } \
 void c_inout_uncounted_##suffix(T* data, T bias) { \
   ++calls; if (data != 0) data[0] = (T)(data[0] / (T)2 + bias / (T)2); \
 } \
 void c_inout_partial_##suffix(T* data, size_t count, T bias) { \
   ++calls; if (count != 0) data[0] = (T)(data[0] / (T)2 + bias / (T)2); \
 } \
 void c_inout_reversed_##suffix(T bias, T* value) { \
   ++calls; *value = (T)(*value / (T)2 + bias / (T)2); \
 }
KIR_INOUT_IMPL(int8_t, i8)
KIR_INOUT_IMPL(int16_t, i16)
KIR_INOUT_IMPL(int32_t, i32)
KIR_INOUT_IMPL(int64_t, i64)
KIR_INOUT_IMPL(uint8_t, u8)
KIR_INOUT_IMPL(uint16_t, u16)
KIR_INOUT_IMPL(uint32_t, u32)
KIR_INOUT_IMPL(uint64_t, u64)
#undef KIR_INOUT_IMPL
void c_inout_reset(void) { calls = 0; }
uint64_t c_inout_calls(void) { return calls; }
