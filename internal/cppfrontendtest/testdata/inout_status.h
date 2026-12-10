// @koichiro
#pragma once
#include <stdint.h>
#include <stddef.h>
#define KIR_STATUS_UPDATE(T, suffix) \
 int32_t c_update_##suffix(T*, T, int32_t, int32_t); \
 int32_t c_update_buffer_##suffix(T*, size_t, T, int32_t, int32_t); \
 int32_t c_update_uncounted_##suffix(T*, T, int32_t, int32_t);
KIR_STATUS_UPDATE(int8_t, i8)
KIR_STATUS_UPDATE(int16_t, i16)
KIR_STATUS_UPDATE(int32_t, i32)
KIR_STATUS_UPDATE(int64_t, i64)
KIR_STATUS_UPDATE(uint8_t, u8)
KIR_STATUS_UPDATE(uint16_t, u16)
KIR_STATUS_UPDATE(uint32_t, u32)
KIR_STATUS_UPDATE(uint64_t, u64)
#undef KIR_STATUS_UPDATE
#define KIR_STATUS_CODE(S, suffix) S c_update_code_##suffix(uint8_t*, uint8_t, S, int32_t);
KIR_STATUS_CODE(int8_t, i8)
KIR_STATUS_CODE(int16_t, i16)
KIR_STATUS_CODE(int32_t, i32)
KIR_STATUS_CODE(int64_t, i64)
KIR_STATUS_CODE(uint8_t, u8)
KIR_STATUS_CODE(uint16_t, u16)
KIR_STATUS_CODE(uint32_t, u32)
KIR_STATUS_CODE(uint64_t, u64)
#undef KIR_STATUS_CODE
