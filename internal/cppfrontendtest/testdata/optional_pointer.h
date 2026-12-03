#ifndef KIR_OPTIONAL_POINTER_H
#define KIR_OPTIONAL_POINTER_H
#include <stdint.h>
#define KIR_OPTIONAL_DECL(T, suffix) \
 T* c_optional_mut_##suffix(T, int32_t); \
 const T* c_optional_const_##suffix(T, int32_t);
KIR_OPTIONAL_DECL(int8_t, i8)
KIR_OPTIONAL_DECL(int16_t, i16)
KIR_OPTIONAL_DECL(int32_t, i32)
KIR_OPTIONAL_DECL(int64_t, i64)
KIR_OPTIONAL_DECL(uint8_t, u8)
KIR_OPTIONAL_DECL(uint16_t, u16)
KIR_OPTIONAL_DECL(uint32_t, u32)
KIR_OPTIONAL_DECL(uint64_t, u64)
#undef KIR_OPTIONAL_DECL
void c_optional_reset(void);
uint64_t c_optional_calls(void);
uint64_t c_optional_after(void);
#endif
