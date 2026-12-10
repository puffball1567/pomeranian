// @koichiro
#include "optional_pointer.h"
#include <stddef.h>
#include <stdio.h>
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
static uint64_t calls;
#define KIR_OPTIONAL_IMPL(T, suffix) \
 T* c_optional_mut_##suffix(T x, int32_t present) { \
   static T values[4095]; ++calls; \
   if (present == 0) return NULL; \
   for (size_t i = 0; i < 4095; ++i) values[i] = x; \
   values[1] = 7; values[2] = 11; return values; \
 } \
 const T* c_optional_const_##suffix(T x, int32_t present) { return c_optional_mut_##suffix(x, present); }
KIR_OPTIONAL_IMPL(int8_t, i8)
KIR_OPTIONAL_IMPL(int16_t, i16)
KIR_OPTIONAL_IMPL(int32_t, i32)
KIR_OPTIONAL_IMPL(int64_t, i64)
KIR_OPTIONAL_IMPL(uint8_t, u8)
KIR_OPTIONAL_IMPL(uint16_t, u16)
KIR_OPTIONAL_IMPL(uint32_t, u32)
KIR_OPTIONAL_IMPL(uint64_t, u64)
#undef KIR_OPTIONAL_IMPL
void c_optional_reset(void) { calls = 0; }
uint64_t c_optional_calls(void) { return calls; }
uint64_t c_optional_after(void) { fputs("after-null", stderr); return 1; }
