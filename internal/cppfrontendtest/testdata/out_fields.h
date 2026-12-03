#ifndef KIR_OUT_FIELDS_H
#define KIR_OUT_FIELDS_H
#include <stdint.h>
#define KIR_FIELDS_DECL(T, suffix) \
 void c_fields_##suffix(T input, int32_t mode, T* first, uint64_t* second); \
 int32_t c_fields_status_##suffix(T input, int32_t mode, T* first, uint64_t* second);
KIR_FIELDS_DECL(int8_t, i8)
KIR_FIELDS_DECL(int16_t, i16)
KIR_FIELDS_DECL(int32_t, i32)
KIR_FIELDS_DECL(int64_t, i64)
KIR_FIELDS_DECL(uint8_t, u8)
KIR_FIELDS_DECL(uint16_t, u16)
KIR_FIELDS_DECL(uint32_t, u32)
KIR_FIELDS_DECL(uint64_t, u64)
#undef KIR_FIELDS_DECL
void c_fields_reset(void);
int32_t c_fields_calls(void);
void c_fields_next(int32_t* first, uint64_t* second);
void c_fields_one(uint32_t* output);
#endif
