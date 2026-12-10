// @koichiro
#include "out_status.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
#define KIR_STATUS_IMPL(T, suffix) \
 int32_t c_status_value_##suffix(T value, int32_t mode, T* output) { \
   if (mode != 1) *output = value; return mode == 1 ? -17 : (mode == 2 ? 29 : 0); \
 } \
 int32_t c_status_buffer_##suffix(T value, int32_t mode, T* output, size_t capacity) { \
   if (mode == 0) { for (size_t i = 0; i < capacity; ++i) output[i] = value; } \
   if (mode == 2 && capacity != 0) output[capacity - 1] = value; \
   return mode == 1 ? -17 : (mode == 2 ? 29 : 0); \
 } \
 T c_status_code_##suffix(T status, uint64_t* output) { *output = 7; return status; }
KIR_STATUS_IMPL(int8_t, i8)
KIR_STATUS_IMPL(int16_t, i16)
KIR_STATUS_IMPL(int32_t, i32)
KIR_STATUS_IMPL(int64_t, i64)
KIR_STATUS_IMPL(uint8_t, u8)
KIR_STATUS_IMPL(uint16_t, u16)
KIR_STATUS_IMPL(uint32_t, u32)
KIR_STATUS_IMPL(uint64_t, u64)
#undef KIR_STATUS_IMPL
static int32_t calls;
void c_status_reset(void) { calls = 0; }
int32_t c_status_next(uint64_t* output) { ++calls; *output = (uint64_t)calls * 2; return calls; }
