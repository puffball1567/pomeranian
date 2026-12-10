// @koichiro
#include "argument_order.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
#define KIR_ORDER_IMPL(T, suffix) \
 int32_t c_order_##suffix(uint32_t* written, size_t ni, const T* input, size_t nt, uint16_t* tail, T bias, size_t nd, T* data) { \
   size_t n = ni < nd ? ni : nd; \
   for (size_t i = 0; i < n; ++i) data[i] = input[n - 1 - i]; \
   if (n != 0) data[0] = bias; \
   if (nt != 0) tail[nt - 1] = 17; \
   *written = (uint32_t)n; \
   return ni > nd ? 29 : 0; \
 }
KIR_ORDER_IMPL(int8_t, i8)
KIR_ORDER_IMPL(int16_t, i16)
KIR_ORDER_IMPL(int32_t, i32)
KIR_ORDER_IMPL(int64_t, i64)
KIR_ORDER_IMPL(uint8_t, u8)
KIR_ORDER_IMPL(uint16_t, u16)
KIR_ORDER_IMPL(uint32_t, u32)
KIR_ORDER_IMPL(uint64_t, u64)
#undef KIR_ORDER_IMPL
static uint64_t calls;
void c_order_reset(void) { calls = 0; }
uint64_t c_order_next(void) { return ++calls; }
uint64_t c_order_calls(void) { return calls; }
uint64_t c_order_join(uint64_t high, uint64_t low) { return high * 10 + low; }
uint64_t c_order_bytes(size_t n, const char* text) {
  uint64_t sum = 0;
  for (size_t i = 0; i < n; ++i) sum += (unsigned char)text[i];
  return sum;
}
