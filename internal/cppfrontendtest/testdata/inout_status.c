// @koichiro
#include "inout_status.h"
_Static_assert(_Generic((uint64_t)0, uint64_t: 1, default: 0), "C11 required");
#define KIR_STATUS_UPDATE(T, suffix) \
 int32_t c_update_##suffix(T* value, T replacement, int32_t code, int32_t mode) { \
   if (mode != 1) *value = replacement; return code; \
 } \
 int32_t c_update_buffer_##suffix(T* values, size_t count, T replacement, int32_t code, int32_t mode) { \
   if (mode == 0) { for (size_t i = 0; i < count; ++i) values[i] = replacement; } \
   else if (mode != 1 && count != 0) values[0] = replacement; return code; \
 } \
 int32_t c_update_uncounted_##suffix(T* values, T replacement, int32_t code, int32_t mode) { \
   if (mode != 1 && values != 0) values[0] = replacement; return code; \
 }
KIR_STATUS_UPDATE(int8_t, i8)
KIR_STATUS_UPDATE(int16_t, i16)
KIR_STATUS_UPDATE(int32_t, i32)
KIR_STATUS_UPDATE(int64_t, i64)
KIR_STATUS_UPDATE(uint8_t, u8)
KIR_STATUS_UPDATE(uint16_t, u16)
KIR_STATUS_UPDATE(uint32_t, u32)
KIR_STATUS_UPDATE(uint64_t, u64)
#undef KIR_STATUS_UPDATE
#define KIR_STATUS_CODE(S, suffix) \
 S c_update_code_##suffix(uint8_t* value, uint8_t replacement, S code, int32_t mode) { \
   if (mode != 1) *value = replacement; return code; \
 }
KIR_STATUS_CODE(int8_t, i8)
KIR_STATUS_CODE(int16_t, i16)
KIR_STATUS_CODE(int32_t, i32)
KIR_STATUS_CODE(int64_t, i64)
KIR_STATUS_CODE(uint8_t, u8)
KIR_STATUS_CODE(uint16_t, u16)
KIR_STATUS_CODE(uint32_t, u32)
KIR_STATUS_CODE(uint64_t, u64)
#undef KIR_STATUS_CODE
