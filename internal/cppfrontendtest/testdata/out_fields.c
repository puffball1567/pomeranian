// @koichiro
#include "out_fields.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
#define KIR_FIELDS_IMPL(T, suffix) \
 void c_fields_##suffix(T input, int32_t mode, T* first, uint64_t* second) { \
   if (mode == 0) { *first = input; *second = 7; } \
   if (mode == 2) *second = 9; \
 } \
 int32_t c_fields_status_##suffix(T input, int32_t mode, T* first, uint64_t* second) { \
   c_fields_##suffix(input, mode, first, second); \
   return mode == 1 ? -17 : (mode == 2 ? 29 : 0); \
 }
KIR_FIELDS_IMPL(int8_t, i8)
KIR_FIELDS_IMPL(int16_t, i16)
KIR_FIELDS_IMPL(int32_t, i32)
KIR_FIELDS_IMPL(int64_t, i64)
KIR_FIELDS_IMPL(uint8_t, u8)
KIR_FIELDS_IMPL(uint16_t, u16)
KIR_FIELDS_IMPL(uint32_t, u32)
KIR_FIELDS_IMPL(uint64_t, u64)
#undef KIR_FIELDS_IMPL
static int32_t calls;
void c_fields_reset(void) { calls = 0; }
int32_t c_fields_calls(void) { return calls; }
void c_fields_next(int32_t* first, uint64_t* second) {
  ++calls;
  *first = calls;
  *second = (uint64_t)calls * 2;
}
void c_fields_one(uint32_t* output) { *output = 7; }
