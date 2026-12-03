#ifndef KIR_ARGUMENT_ORDER_H
#define KIR_ARGUMENT_ORDER_H
#include <stdint.h>
#include <stddef.h>
#define KIR_ORDER_DECL(T, suffix) \
 int32_t c_order_##suffix(uint32_t*, size_t, const T*, size_t, uint16_t*, T, size_t, T*);
KIR_ORDER_DECL(int8_t, i8)
KIR_ORDER_DECL(int16_t, i16)
KIR_ORDER_DECL(int32_t, i32)
KIR_ORDER_DECL(int64_t, i64)
KIR_ORDER_DECL(uint8_t, u8)
KIR_ORDER_DECL(uint16_t, u16)
KIR_ORDER_DECL(uint32_t, u32)
KIR_ORDER_DECL(uint64_t, u64)
#undef KIR_ORDER_DECL
void c_order_reset(void);
uint64_t c_order_next(void);
uint64_t c_order_calls(void);
uint64_t c_order_join(uint64_t high, uint64_t low);
uint64_t c_order_bytes(size_t n, const char* text);
#endif
