#ifndef KIR_OUT_STATUS_H
#define KIR_OUT_STATUS_H
#include <stdint.h>
#include <stddef.h>
#define KIR_STATUS_DECL(T, suffix) \
 int32_t c_status_value_##suffix(T value, int32_t mode, T* output); \
 int32_t c_status_buffer_##suffix(T value, int32_t mode, T* output, size_t capacity); \
 T c_status_code_##suffix(T status, uint64_t* output);
KIR_STATUS_DECL(int8_t, i8)
KIR_STATUS_DECL(int16_t, i16)
KIR_STATUS_DECL(int32_t, i32)
KIR_STATUS_DECL(int64_t, i64)
KIR_STATUS_DECL(uint8_t, u8)
KIR_STATUS_DECL(uint16_t, u16)
KIR_STATUS_DECL(uint32_t, u32)
KIR_STATUS_DECL(uint64_t, u64)
#undef KIR_STATUS_DECL
void c_status_reset(void);
int32_t c_status_next(uint64_t* output);
#endif
