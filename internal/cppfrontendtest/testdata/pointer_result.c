// @koichiro
#include "pointer_result.h"
#include <stdio.h>
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
static uint64_t calls;
#define KIR_POINTER_IMPL(T, suffix) \
 T* c_pointer_mut_##suffix(T x) { \
   static T values[4096]; \
   for (size_t i = 0; i < 4096; ++i) values[i] = x; \
   values[1] = 7; values[2] = 11; ++calls; return values; \
 } \
 const T* c_pointer_const_##suffix(T x) { return c_pointer_mut_##suffix(x); } \
 const T* c_pointer_borrow_##suffix(size_t n, const T* input) { return n >= 3 ? input + n - 3 : NULL; }
KIR_POINTER_IMPL(int8_t, i8)
KIR_POINTER_IMPL(int16_t, i16)
KIR_POINTER_IMPL(int32_t, i32)
KIR_POINTER_IMPL(int64_t, i64)
KIR_POINTER_IMPL(uint8_t, u8)
KIR_POINTER_IMPL(uint16_t, u16)
KIR_POINTER_IMPL(uint32_t, u32)
KIR_POINTER_IMPL(uint64_t, u64)
#undef KIR_POINTER_IMPL
uint8_t* c_pointer_null(void) { return NULL; }
const uint8_t* c_pointer_const_null(void) { return NULL; }
void c_pointer_reset(void) { calls = 0; }
uint64_t c_pointer_calls(void) { return calls; }
uint64_t c_pointer_after(void) { fputs("after-null", stderr); return 1; }
