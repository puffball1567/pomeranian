#ifndef KIR_OUT_MIXED_H
#define KIR_OUT_MIXED_H
#include <stdint.h>
#include <stddef.h>
#define KIR_MIXED_DECL(T, suffix) \
 void c_mixed_plain_##suffix(T input, int32_t mode, uint16_t* tail, size_t ntail, uint32_t* written, T* data, size_t ndata); \
 int32_t c_mixed_status_##suffix(T input, int32_t mode, uint16_t* tail, size_t ntail, uint32_t* written, T* data, size_t ndata);
KIR_MIXED_DECL(int8_t, i8)
KIR_MIXED_DECL(int16_t, i16)
KIR_MIXED_DECL(int32_t, i32)
KIR_MIXED_DECL(int64_t, i64)
KIR_MIXED_DECL(uint8_t, u8)
KIR_MIXED_DECL(uint16_t, u16)
KIR_MIXED_DECL(uint32_t, u32)
KIR_MIXED_DECL(uint64_t, u64)
#undef KIR_MIXED_DECL
#endif
