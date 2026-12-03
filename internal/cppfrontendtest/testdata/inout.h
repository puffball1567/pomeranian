#pragma once
#include <stdint.h>
#include <stddef.h>
#define KIR_INOUT_DECL(T, suffix) \
 void c_inout_value_##suffix(T*, T); \
 void c_inout_buffer_##suffix(T*, size_t, T); \
 void c_inout_uncounted_##suffix(T*, T); \
 void c_inout_partial_##suffix(T*, size_t, T); \
 void c_inout_reversed_##suffix(T, T*);
KIR_INOUT_DECL(int8_t, i8)
KIR_INOUT_DECL(int16_t, i16)
KIR_INOUT_DECL(int32_t, i32)
KIR_INOUT_DECL(int64_t, i64)
KIR_INOUT_DECL(uint8_t, u8)
KIR_INOUT_DECL(uint16_t, u16)
KIR_INOUT_DECL(uint32_t, u32)
KIR_INOUT_DECL(uint64_t, u64)
#undef KIR_INOUT_DECL
void c_inout_reset(void);
uint64_t c_inout_calls(void);
